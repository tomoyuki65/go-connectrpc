package streaming

import (
	"context"
	"errors"
	"io"
	"iter"

	"google.golang.org/protobuf/proto"

	streamingv1 "go-connectrpc/gen/streaming/v1"
	"go-connectrpc/gen/streaming/v1/streamingv1connect"
	usecase "go-connectrpc/internal/supporting/streaming"
)

type Handler struct {
	usecase usecase.Usecase
}

// StreamingServiceHandler を満たしていることをコンパイル時に確認する
var _ streamingv1connect.StreamingServiceHandler = (*Handler)(nil)

func NewHandler(u usecase.Usecase) *Handler {
	return &Handler{usecase: u}
}

func (h *Handler) CountDown(ctx context.Context, req *streamingv1.CountDownRequest, stream streamingv1connect.StreamingServiceCountDownServerStream) error {
	for value, err := range h.usecase.CountDown(ctx, req.GetStart()) {
		if err != nil {
			return err
		}
		// 次の数値を待つ前に、1件ずつ送信する
		if err := stream.Send(&streamingv1.CountDownResponse{Value: proto.Int32(value)}); err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) SummarizeNumbers(ctx context.Context, stream streamingv1connect.StreamingServiceSummarizeNumbersServerStream) (*streamingv1.SummarizeNumbersResponse, error) {
	summary, err := h.usecase.SummarizeNumbers(ctx, receiveNumbers(stream.Receive))
	if err != nil {
		return nil, err
	}
	return &streamingv1.SummarizeNumbersResponse{
		Count:   summary.Count,
		Sum:     summary.Sum,
		Average: summary.Average,
	}, nil
}

func (h *Handler) AccumulateNumbers(ctx context.Context, stream streamingv1connect.StreamingServiceAccumulateNumbersServerStream) error {
	for summary, err := range h.usecase.AccumulateNumbers(ctx, receiveNumbers(stream.Receive)) {
		if err != nil {
			return err
		}
		// 次の数値を受信する前に、その時点の集計結果を送信する
		if err := stream.Send(&streamingv1.AccumulateNumbersResponse{
			Count:   summary.Count,
			Sum:     summary.Sum,
			Average: summary.Average,
		}); err != nil {
			return err
		}
	}
	return nil
}

// receiveを繰り返し呼び出し、数値を1件ずつ受信するイテレーターを返す
// リクエストの型はRPCごとに異なるため、GetValueを持つ型を共通で扱えるようにする
func receiveNumbers[T interface{ GetValue() int32 }](receive func() (T, error)) iter.Seq2[int32, error] {
	return func(yield func(int32, error) bool) {
		for {
			// protoに書いたチェックは、1件受信するごとに実行される
			req, err := receive()
			// クライアントの送信が完了
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				yield(0, err)
				return
			}
			if !yield(req.GetValue(), nil) {
				return
			}
		}
	}
}
