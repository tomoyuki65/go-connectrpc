package di

import (
	// apihellohandler "go-connectrpc/internal/presentation/handler/supporting/api/hello"
	// apitexthandler "go-connectrpc/internal/presentation/handler/supporting/api/text"
	hellohandler "go-connectrpc/internal/presentation/handler/supporting/hello"
	streaminghandler "go-connectrpc/internal/presentation/handler/supporting/streaming"
	texthandler "go-connectrpc/internal/presentation/handler/supporting/text"
	"go-connectrpc/internal/supporting/hello"
	"go-connectrpc/internal/supporting/streaming"
	"go-connectrpc/internal/supporting/text"
)

type Container struct {
	// RPC用ハンドラー
	HelloHandler     *hellohandler.Handler
	TextHandler      *texthandler.Handler
	StreamingHandler *streaminghandler.Handler

	// REST用ハンドラー
	// APIHelloHandler *apihellohandler.Handler
	// APITextHandler  *apitexthandler.Handler
}

func NewContainer() *Container {
	// ユースケースの生成
	helloUsecase := hello.NewUsecase()
	textUsecase := text.NewUsecase()
	streamingUsecase := streaming.NewUsecase()

	return &Container{
		HelloHandler:     hellohandler.NewHandler(helloUsecase),
		TextHandler:      texthandler.NewHandler(textUsecase),
		StreamingHandler: streaminghandler.NewHandler(streamingUsecase),

		// APIHelloHandler: apihellohandler.NewHandler(helloUsecase),
		// APITextHandler:  apitexthandler.NewHandler(textUsecase),
	}
}
