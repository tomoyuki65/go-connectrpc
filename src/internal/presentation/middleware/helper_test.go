//go:build unit

package middleware_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/require"

	textv1 "go-connectrpc/gen/text/v1"
)

// テスト用のクライアントストリーミングRPC
var streamSpec = connect.Spec{
	StreamType: connect.StreamTypeClient,
	Schema:     textv1.File_text_v1_text_proto.Services().ByName("TextService").Methods().ByName("EchoText"),
	Procedure:  "/test.v1.TestService/Stream",
}

// HTTP/2でRPCを開始し、サーバーが1つ目のメッセージを受信した状態のストリームを返す
func startStream(t *testing.T, serverTimeout time.Duration, wrap func(http.Handler) http.Handler) connect.ClientStream {
	t.Helper()

	// クライアントが送信を終えるまで受信し、最後に空のレスポンスを返すサーバー
	received := make(chan struct{}, 10)
	rpcServer := connect.NewServer()
	rpcServer.Register(connect.Method{
		Spec: streamSpec,
		Handler: func(_ context.Context, _ connect.Spec, stream connect.ServerStream) error {
			for {
				err := stream.Receive(&textv1.EchoTextRequest{})
				if errors.Is(err, io.EOF) {
					return stream.Send(&textv1.EchoTextResponse{})
				}
				if err != nil {
					return err
				}
				received <- struct{}{}
			}
		},
	})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpcServer)

	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)

	server := httptest.NewUnstartedServer(wrap(mux))
	server.Config.Protocols = protocols
	server.Config.ReadTimeout = serverTimeout
	server.Config.WriteTimeout = serverTimeout
	server.Start()
	t.Cleanup(server.Close)

	transport := &http.Transport{Protocols: protocols}
	t.Cleanup(transport.CloseIdleConnections)
	client := connect.NewClient(connecthttp.NewTransport(&http.Client{Transport: transport}, server.URL))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	stream, err := client.CallClientStream(ctx, streamSpec)
	require.NoError(t, err)
	t.Cleanup(func() { _ = stream.Close() })

	require.NoError(t, stream.Send(&textv1.EchoTextRequest{}))
	select {
	case <-received:
	case <-ctx.Done():
		require.Fail(t, "メッセージがサーバーに届かない")
	}

	return stream
}
