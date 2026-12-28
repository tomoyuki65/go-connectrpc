package text

import "context"

type Usecase interface {
	EchoText(ctx context.Context, text string) (string, error)
}

type usecase struct{}

func NewUsecase() Usecase {
	return &usecase{}
}

func (u *usecase) EchoText(ctx context.Context, text string) (string, error) {
	return text, nil
}
