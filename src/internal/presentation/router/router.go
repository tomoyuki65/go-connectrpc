package router

import (
	// "fmt"
	"net/http"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/grpcreflect/v2"
	"connectrpc.com/validate"

	// "go-connectrpc/gen/api/hello/v1/apihellov1connect"
	// "go-connectrpc/gen/api/text/v1/apitextv1connect"
	"go-connectrpc/gen/hello/v1/hellov1connect"
	"go-connectrpc/gen/streaming/v1/streamingv1connect"
	"go-connectrpc/gen/text/v1/textv1connect"
	"go-connectrpc/internal/di"
	"go-connectrpc/internal/presentation/middleware"
)

// ストリーミング用のタイムアウト設定
// ここで設定した時間を超えると、サーバーはクライアントとの接続を切断する
// 指定がない場合は、HTTP_READ_TIMEOUTとHTTP_WRITE_TIMEOUTが適用される
var streamTimeouts = map[string]time.Duration{
	streamingv1connect.StreamingServiceSummarizeNumbersProcedure:  5 * time.Minute,
	streamingv1connect.StreamingServiceAccumulateNumbersProcedure: 5 * time.Minute,
}

func NewRouter(c *di.Container, rpcOptions ...connecthttp.Option) (http.Handler, error) {
	// RPC用サーバー設定
	// validate.NewServerInterceptor()で、protoのバリデーションチェックを実行
	rpcServer := connect.NewServer(validate.NewServerInterceptor())

	// RPC用ルーティング設定
	hellov1connect.RegisterHelloServiceHandler(rpcServer, c.HelloHandler)
	textv1connect.RegisterTextServiceHandler(rpcServer, c.TextHandler)
	streamingv1connect.RegisterStreamingServiceHandler(rpcServer, c.StreamingHandler)

	// gRPCサーバーリフレクションを有効化（Mountより前に設定必要）
	grpcreflect.Register(rpcServer)

	// ルーター設定
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpcServer, rpcOptions...)

	// REST用サーバー設定
	// restServer := connect.NewServer(validate.NewServerInterceptor())

	// REST用ルーティング設定
	// apihellov1connect.RegisterHelloServiceHandler(restServer, c.APIHelloHandler)
	// apitextv1connect.RegisterTextServiceHandler(restServer, c.APITextHandler)

	// REST用ルーター設定
	// restMux := http.NewServeMux()
	// if err := vanguard.Mount(restMux, restServer); err != nil {
	// 	return nil, fmt.Errorf("mount REST routes: %w", err)
	// }

	// ルーター設定にREST用のルーター設定を追加
	// mux.Handle("/api/", restMux)

	// ストリーミングの場合は個別にタイムアウト設定を可能とする
	return middleware.StreamTimeout(mux, streamTimeouts), nil
}
