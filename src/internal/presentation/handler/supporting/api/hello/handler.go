package hello

import (
	"context"

	apihellov1 "go-connectrpc/gen/api/hello/v1"
	"go-connectrpc/gen/api/hello/v1/apihellov1connect"
	usecase "go-connectrpc/internal/supporting/hello"
)

type Handler struct {
	usecase usecase.Usecase
}

// HelloServiceHandler を満たしていることをコンパイル時に確認する
var _ apihellov1connect.HelloServiceHandler = (*Handler)(nil)

func NewHandler(u usecase.Usecase) *Handler {
	return &Handler{usecase: u}
}

func (h *Handler) SayHello(ctx context.Context, req *apihellov1.SayHelloRequest) (*apihellov1.SayHelloResponse, error) {
	message, err := h.usecase.SayHello(ctx)
	if err != nil {
		return nil, err
	}
	return &apihellov1.SayHelloResponse{Message: message}, nil
}
