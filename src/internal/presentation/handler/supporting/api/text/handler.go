package text

import (
	"context"

	apitextv1 "go-connectrpc/gen/api/text/v1"
	"go-connectrpc/gen/api/text/v1/apitextv1connect"
	usecase "go-connectrpc/internal/supporting/text"
)

type Handler struct {
	usecase usecase.Usecase
}

// TextServiceHandler を満たしていることをコンパイル時に確認する
var _ apitextv1connect.TextServiceHandler = (*Handler)(nil)

func NewHandler(u usecase.Usecase) *Handler {
	return &Handler{usecase: u}
}

func (h *Handler) EchoText(ctx context.Context, req *apitextv1.EchoTextRequest) (*apitextv1.EchoTextResponse, error) {
	text, err := h.usecase.EchoText(ctx, req.GetText())
	if err != nil {
		return nil, err
	}
	return &apitextv1.EchoTextResponse{Text: text}, nil
}
