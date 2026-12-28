package hello

import (
	"context"

	hellov1 "go-connectrpc/gen/hello/v1"
	"go-connectrpc/gen/hello/v1/hellov1connect"
	usecase "go-connectrpc/internal/supporting/hello"
)

type Handler struct {
	usecase usecase.Usecase
}

// HelloServiceHandler を満たしていることをコンパイル時に確認する
var _ hellov1connect.HelloServiceHandler = (*Handler)(nil)

func NewHandler(u usecase.Usecase) *Handler {
	return &Handler{usecase: u}
}

func (h *Handler) SayHello(ctx context.Context, req *hellov1.SayHelloRequest) (*hellov1.SayHelloResponse, error) {
	message, err := h.usecase.SayHello(ctx)
	if err != nil {
		return nil, err
	}
	return &hellov1.SayHelloResponse{Message: message}, nil
}
