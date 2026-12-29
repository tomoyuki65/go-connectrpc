//go:build integration

package streaming_test

import (
	"errors"
	"io"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	streamingv1 "go-connectrpc/gen/streaming/v1"
	"go-connectrpc/gen/streaming/v1/streamingv1connect"
	"go-connectrpc/tests/integration/testutil"
)

// 1回のリクエストに対して、1秒ごとに1件ずつ返ることを確認する
func TestStreamingService_CountDown(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := streamingv1connect.NewStreamingServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			stream, err := client.CountDown(t.Context(), &streamingv1.CountDownRequest{Start: 2})
			require.NoError(t, err)
			defer func() { _ = stream.Close() }()

			var got []int32
			var first time.Time
			for {
				res, err := stream.Receive()
				if errors.Is(err, io.EOF) {
					break
				}
				require.NoError(t, err)
				if len(got) == 0 {
					first = time.Now()
				}
				got = append(got, res.GetValue())
			}
			assert.Equal(t, []int32{2, 1, 0}, got)
			// まとめて届いた場合は、ほぼ0秒になる（実際の時計を使うため、余裕を持たせる）
			assert.Greater(t, time.Since(first), 1500*time.Millisecond)
		})
	}
}

func TestStreamingService_CountDown_ValidationError(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := streamingv1connect.NewStreamingServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			stream, err := client.CountDown(t.Context(), &streamingv1.CountDownRequest{Start: 11})
			require.NoError(t, err)
			defer func() { _ = stream.Close() }()

			_, err = stream.Receive()
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		})
	}
}

func TestStreamingService_SummarizeNumbers(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := streamingv1connect.NewStreamingServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			stream, err := client.SummarizeNumbers(t.Context())
			require.NoError(t, err)
			for _, v := range []int32{10, 20, 45} {
				require.NoError(t, stream.Send(&streamingv1.SummarizeNumbersRequest{Value: proto.Int32(v)}))
			}

			res, err := stream.CloseAndReceive()
			require.NoError(t, err)
			assert.Equal(t, int64(3), res.GetCount())
			assert.Equal(t, int64(75), res.GetSum())
			assert.InDelta(t, 25.0, res.GetAverage(), 0)
		})
	}
}

// ストリームの途中で不正な値を送信した場合に、エラーになることを確認する
func TestStreamingService_SummarizeNumbers_ValidationError(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := streamingv1connect.NewStreamingServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			stream, err := client.SummarizeNumbers(t.Context())
			require.NoError(t, err)
			for _, v := range []int32{10, 1001, 20} {
				err := stream.Send(&streamingv1.SummarizeNumbersRequest{Value: proto.Int32(v)})
				// サーバーが先にエラーを返した場合はio.EOFになる（実際のエラーはCloseAndReceiveで受け取る）
				if errors.Is(err, io.EOF) {
					break
				}
				require.NoError(t, err)
			}

			_, err = stream.CloseAndReceive()
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		})
	}
}

// 1件送信するごとに、送信完了を待たずにその時点の集計結果が返ることを確認する
func TestStreamingService_AccumulateNumbers(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := streamingv1connect.NewStreamingServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			stream, err := client.AccumulateNumbers(t.Context())
			require.NoError(t, err)
			defer func() { _ = stream.Close() }()

			steps := []struct {
				value       int32
				wantSum     int64
				wantAverage float64
			}{
				{value: 10, wantSum: 10, wantAverage: 10},
				{value: 20, wantSum: 30, wantAverage: 15},
				{value: 60, wantSum: 90, wantAverage: 30},
			}
			for i, step := range steps {
				require.NoError(t, stream.Send(&streamingv1.AccumulateNumbersRequest{Value: proto.Int32(step.value)}))

				res, err := stream.Receive()
				require.NoError(t, err)
				assert.Equal(t, int64(i+1), res.GetCount())
				assert.Equal(t, step.wantSum, res.GetSum())
				assert.InDelta(t, step.wantAverage, res.GetAverage(), 0)
			}

			require.NoError(t, stream.CloseSend())
			_, err = stream.Receive()
			require.ErrorIs(t, err, io.EOF)
		})
	}
}

// 不正な値を送信した場合に、それまでの結果を受信した後でエラーになることを確認する
func TestStreamingService_AccumulateNumbers_ValidationError(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := streamingv1connect.NewStreamingServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			stream, err := client.AccumulateNumbers(t.Context())
			require.NoError(t, err)
			defer func() { _ = stream.Close() }()

			require.NoError(t, stream.Send(&streamingv1.AccumulateNumbersRequest{Value: proto.Int32(10)}))
			res, err := stream.Receive()
			require.NoError(t, err)
			assert.Equal(t, int64(10), res.GetSum())

			require.NoError(t, stream.Send(&streamingv1.AccumulateNumbersRequest{Value: proto.Int32(1001)}))
			_, err = stream.Receive()
			require.Error(t, err)
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		})
	}
}
