//go:build unit

package streaming_test

import (
	"context"
	"errors"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/proto"

	streamingv1 "go-connectrpc/gen/streaming/v1"
	"go-connectrpc/gen/streaming/v1/streamingv1connect"
	"go-connectrpc/internal/di"
	handler "go-connectrpc/internal/presentation/handler/supporting/streaming"
	"go-connectrpc/internal/presentation/router"
	usecase "go-connectrpc/internal/supporting/streaming"
	mockstreaming "go-connectrpc/internal/supporting/streaming/mock"
)

// 本番と同じルーターにテスト対象のハンドラーだけを設定し、サーバーストリームを開く
func openCountDown(ctx context.Context, t *testing.T, mockUsecase *mockstreaming.MockUsecase, start int32) streamingv1connect.StreamingServiceCountDownClientStream {
	t.Helper()

	r, err := router.NewRouter(&di.Container{
		StreamingHandler: handler.NewHandler(mockUsecase),
	})
	require.NoError(t, err)

	server := httptest.NewServer(r)
	t.Cleanup(server.Close)

	client := streamingv1connect.NewStreamingServiceClient(
		connect.NewClient(connecthttp.NewTransport(server.Client(), server.URL)),
	)

	stream, err := client.CountDown(ctx, &streamingv1.CountDownRequest{Start: start})
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })

	return stream
}

func TestHandler_CountDown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		start int32
	}{
		{name: "下限の1は許可する", start: 1},
		{name: "上限の10は許可する", start: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 入力値と区別できるように、モックは固定の値を返す
			values := []int32{30, 20, 0}

			// クライアントが受信するまで次に進まず、まとめて送信していないことを確認する
			received := make(chan struct{})
			mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().CountDown(gomock.Any(), tt.start).DoAndReturn(
				func(ctx context.Context, _ int32) iter.Seq2[int32, error] {
					return func(yield func(int32, error) bool) {
						for _, v := range values {
							if !yield(v, nil) {
								return
							}
							select {
							case <-received:
							case <-ctx.Done():
								return
							}
						}
					}
				},
			).Times(1)

			// 1件ずつ届かない場合に、テストが止まり続けないようにする
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			stream := openCountDown(ctx, t, mockUsecase, tt.start)
			for _, want := range values {
				res, err := stream.Receive()
				require.NoError(t, err)
				// 0も省略されず、値が設定された状態で届く
				assert.Equal(t, proto.Int32(want), res.Value)
				received <- struct{}{}
			}

			_, err := stream.Receive()
			require.ErrorIs(t, err, io.EOF)
		})
	}
}

func TestHandler_CountDown_ValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		start int32
	}{
		{name: "startが未指定（0）", start: 0},
		{name: "startが下限未満", start: -1},
		{name: "startが上限超過", start: 11},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// ユースケースは呼ばれない
			mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))

			_, err := openCountDown(t.Context(), t, mockUsecase, tt.start).Receive()
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.ErrorContains(t, err, "validation error: start: must be greater than or equal to 1 and less than or equal to 10")
		})
	}
}

// 途中でエラーになった場合に、それまでの数値を受信した後でエラーになることを確認する
func TestHandler_CountDown_UsecaseError(t *testing.T) {
	t.Parallel()

	mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
	mockUsecase.EXPECT().CountDown(gomock.Any(), gomock.Any()).Return(
		func(yield func(int32, error) bool) {
			if yield(3, nil) {
				yield(0, errors.New("usecase error"))
			}
		},
	).Times(1)

	stream := openCountDown(t.Context(), t, mockUsecase, 3)

	res, err := stream.Receive()
	require.NoError(t, err)
	assert.Equal(t, int32(3), res.GetValue())

	_, err = stream.Receive()
	require.Error(t, err)
	assert.Equal(t, connect.CodeUnknown, connect.CodeOf(err))
}

// クライアントが切断した場合に、ユースケースのcontextがキャンセルされることを確認する
func TestHandler_CountDown_ClientCancel(t *testing.T) {
	t.Parallel()

	canceled := make(chan struct{})
	mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
	mockUsecase.EXPECT().CountDown(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, _ int32) iter.Seq2[int32, error] {
			return func(yield func(int32, error) bool) {
				if !yield(3, nil) {
					return
				}
				<-ctx.Done()
				close(canceled)
				yield(0, ctx.Err())
			}
		},
	).Times(1)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	stream := openCountDown(ctx, t, mockUsecase, 3)
	_, err := stream.Receive()
	require.NoError(t, err)

	cancel()
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("切断後もユースケースのcontextがキャンセルされていない")
	}

	_, err = stream.Receive()
	require.Error(t, err)
	assert.Equal(t, connect.CodeCanceled, connect.CodeOf(err))
}

// valuesを1件ずつ設定したリクエストの一覧を返す
func newRequests(values ...int32) []*streamingv1.SummarizeNumbersRequest {
	reqs := make([]*streamingv1.SummarizeNumbersRequest, 0, len(values))
	for _, v := range values {
		reqs = append(reqs, &streamingv1.SummarizeNumbersRequest{Value: proto.Int32(v)})
	}
	return reqs
}

// 本番と同じルーターにテスト対象のハンドラーだけを設定し、reqsを1件ずつ送信する
func summarizeNumbers(t *testing.T, mockUsecase *mockstreaming.MockUsecase, reqs []*streamingv1.SummarizeNumbersRequest) (*streamingv1.SummarizeNumbersResponse, error) {
	t.Helper()

	r, err := router.NewRouter(&di.Container{
		StreamingHandler: handler.NewHandler(mockUsecase),
	})
	require.NoError(t, err)

	server := httptest.NewServer(r)
	t.Cleanup(server.Close)

	client := streamingv1connect.NewStreamingServiceClient(
		connect.NewClient(connecthttp.NewTransport(server.Client(), server.URL)),
	)

	stream, err := client.SummarizeNumbers(t.Context())
	require.NoError(t, err)
	for _, req := range reqs {
		err := stream.Send(req)
		// サーバーが先にエラーを返した場合はio.EOFになる（実際のエラーはCloseAndReceiveで受け取る）
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
	}

	return stream.CloseAndReceive()
}

// イテレーターから最後まで、またはエラーになるまで数値を取り出す
func collect(numbers iter.Seq2[int32, error]) ([]int32, error) {
	var got []int32
	for n, err := range numbers {
		if err != nil {
			return got, err
		}
		got = append(got, n)
	}
	return got, nil
}

func TestHandler_SummarizeNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values []int32
	}{
		{name: "受信した数値を順番通りに渡す", values: []int32{3, 1, 2}},
		{name: "下限の0と上限の1000は許可する", values: []int32{0, 1000}},
		{name: "1件も送信せずに完了できる", values: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 入力値と区別できるように、モックは固定の値を返す
			mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().SummarizeNumbers(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, numbers iter.Seq2[int32, error]) (usecase.Summary, error) {
					got, err := collect(numbers)
					assert.NoError(t, err)
					assert.Equal(t, tt.values, got)
					return usecase.Summary{Count: 7, Sum: 8, Average: 9.5}, nil
				},
			).Times(1)

			res, err := summarizeNumbers(t, mockUsecase, newRequests(tt.values...))
			require.NoError(t, err)
			assert.Equal(t, int64(7), res.GetCount())
			assert.Equal(t, int64(8), res.GetSum())
			assert.InDelta(t, 9.5, res.GetAverage(), 0)
		})
	}
}

func TestHandler_SummarizeNumbers_ValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		req         *streamingv1.SummarizeNumbersRequest
		wantMessage string
	}{
		{
			name:        "valueが未指定",
			req:         &streamingv1.SummarizeNumbersRequest{},
			wantMessage: "validation error: value: value is required",
		},
		{
			name:        "valueが下限未満",
			req:         &streamingv1.SummarizeNumbersRequest{Value: proto.Int32(-1)},
			wantMessage: "validation error: value: must be greater than or equal to 0 and less than or equal to 1000",
		},
		{
			name:        "valueが上限超過",
			req:         &streamingv1.SummarizeNumbersRequest{Value: proto.Int32(1001)},
			wantMessage: "validation error: value: must be greater than or equal to 0 and less than or equal to 1000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 不正な値より前の数値だけが渡され、不正な値の時点でエラーになる
			mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().SummarizeNumbers(gomock.Any(), gomock.Any()).DoAndReturn(
				func(_ context.Context, numbers iter.Seq2[int32, error]) (usecase.Summary, error) {
					got, err := collect(numbers)
					assert.Equal(t, []int32{10}, got)
					return usecase.Summary{}, err
				},
			).Times(1)

			reqs := append(newRequests(10), tt.req)
			reqs = append(reqs, newRequests(20)...)

			_, err := summarizeNumbers(t, mockUsecase, reqs)
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.ErrorContains(t, err, tt.wantMessage)
		})
	}
}

func TestHandler_SummarizeNumbers_UsecaseError(t *testing.T) {
	t.Parallel()

	mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
	mockUsecase.EXPECT().SummarizeNumbers(gomock.Any(), gomock.Any()).
		Return(usecase.Summary{}, errors.New("usecase error")).Times(1)

	_, err := summarizeNumbers(t, mockUsecase, newRequests(1))
	require.Error(t, err)
	assert.Equal(t, connect.CodeUnknown, connect.CodeOf(err))
}

// 本番と同じルーターにテスト対象のハンドラーだけを設定し、双方向ストリームを開く
func openAccumulateNumbers(t *testing.T, mockUsecase *mockstreaming.MockUsecase) streamingv1connect.StreamingServiceAccumulateNumbersClientStream {
	t.Helper()

	r, err := router.NewRouter(&di.Container{
		StreamingHandler: handler.NewHandler(mockUsecase),
	})
	require.NoError(t, err)

	// 双方向ストリーミングはHTTP/2が必須のため、h2cで通信する
	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)

	server := httptest.NewUnstartedServer(r)
	server.Config.Protocols = protocols
	server.Start()
	t.Cleanup(server.Close)

	transport := &http.Transport{Protocols: protocols}
	t.Cleanup(transport.CloseIdleConnections)

	client := streamingv1connect.NewStreamingServiceClient(
		connect.NewClient(connecthttp.NewTransport(&http.Client{Transport: transport}, server.URL)),
	)

	stream, err := client.AccumulateNumbers(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })

	return stream
}

// 受け取った数値をSumに設定した、固定の集計結果を1件ずつ返す
func echoSummaries(_ context.Context, numbers iter.Seq2[int32, error]) iter.Seq2[usecase.Summary, error] {
	return func(yield func(usecase.Summary, error) bool) {
		for n, err := range numbers {
			if !yield(usecase.Summary{Count: 7, Sum: int64(n), Average: 9.5}, err) || err != nil {
				return
			}
		}
	}
}

func TestHandler_AccumulateNumbers(t *testing.T) {
	t.Parallel()

	mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
	mockUsecase.EXPECT().AccumulateNumbers(gomock.Any(), gomock.Any()).DoAndReturn(echoSummaries).Times(1)

	stream := openAccumulateNumbers(t, mockUsecase)

	// 1件送信するごとに受信し、送信完了を待たずに返ることを確認する（下限の0と上限の1000も許可する）
	for _, v := range []int32{3, 0, 1000} {
		require.NoError(t, stream.Send(&streamingv1.AccumulateNumbersRequest{Value: proto.Int32(v)}))
		res, err := stream.Receive()
		require.NoError(t, err)
		assert.Equal(t, int64(7), res.GetCount())
		assert.Equal(t, int64(v), res.GetSum())
		assert.InDelta(t, 9.5, res.GetAverage(), 0)
	}

	require.NoError(t, stream.CloseSend())
	_, err := stream.Receive()
	require.ErrorIs(t, err, io.EOF)
}

func TestHandler_AccumulateNumbers_ValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		req         *streamingv1.AccumulateNumbersRequest
		wantMessage string
	}{
		{
			name:        "valueが未指定",
			req:         &streamingv1.AccumulateNumbersRequest{},
			wantMessage: "validation error: value: value is required",
		},
		{
			name:        "valueが下限未満",
			req:         &streamingv1.AccumulateNumbersRequest{Value: proto.Int32(-1)},
			wantMessage: "validation error: value: must be greater than or equal to 0 and less than or equal to 1000",
		},
		{
			name:        "valueが上限超過",
			req:         &streamingv1.AccumulateNumbersRequest{Value: proto.Int32(1001)},
			wantMessage: "validation error: value: must be greater than or equal to 0 and less than or equal to 1000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().AccumulateNumbers(gomock.Any(), gomock.Any()).DoAndReturn(echoSummaries).Times(1)

			stream := openAccumulateNumbers(t, mockUsecase)

			// 不正な値より前の結果は受信でき、不正な値の時点でエラーになる
			require.NoError(t, stream.Send(&streamingv1.AccumulateNumbersRequest{Value: proto.Int32(10)}))
			res, err := stream.Receive()
			require.NoError(t, err)
			assert.Equal(t, int64(10), res.GetSum())

			require.NoError(t, stream.Send(tt.req))
			_, err = stream.Receive()
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.ErrorContains(t, err, tt.wantMessage)
		})
	}
}

func TestHandler_AccumulateNumbers_UsecaseError(t *testing.T) {
	t.Parallel()

	mockUsecase := mockstreaming.NewMockUsecase(gomock.NewController(t))
	mockUsecase.EXPECT().AccumulateNumbers(gomock.Any(), gomock.Any()).Return(
		func(yield func(usecase.Summary, error) bool) {
			yield(usecase.Summary{}, errors.New("usecase error"))
		},
	).Times(1)

	stream := openAccumulateNumbers(t, mockUsecase)
	require.NoError(t, stream.CloseSend())

	_, err := stream.Receive()
	require.Error(t, err)
	assert.Equal(t, connect.CodeUnknown, connect.CodeOf(err))
}
