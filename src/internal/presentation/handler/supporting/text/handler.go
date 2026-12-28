package text

import (
	"context"

	textv1 "go-connectrpc/gen/text/v1"
	"go-connectrpc/gen/text/v1/textv1connect"
	usecase "go-connectrpc/internal/supporting/text"
)

type Handler struct {
	usecase usecase.Usecase
}

// TextServiceHandler を満たしていることをコンパイル時に確認する
var _ textv1connect.TextServiceHandler = (*Handler)(nil)

func NewHandler(u usecase.Usecase) *Handler {
	return &Handler{usecase: u}
}

func (h *Handler) EchoText(ctx context.Context, req *textv1.EchoTextRequest) (*textv1.EchoTextResponse, error) {
	// ここに来た時点で、protoに書いたチェックは通っている
	text, err := h.usecase.EchoText(ctx, req.GetText())
	if err != nil {
		return nil, err
	}
	return &textv1.EchoTextResponse{Text: text}, nil
}
