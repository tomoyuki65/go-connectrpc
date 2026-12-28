package hello

import "context"

type Usecase interface {
	SayHello(ctx context.Context) (string, error)
}

type usecase struct{}

func NewUsecase() Usecase {
	return &usecase{}
}

func (u *usecase) SayHello(ctx context.Context) (string, error) {
	return "Hello World !!", nil
}
