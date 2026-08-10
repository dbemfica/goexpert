package service

import "context"

type ServiceInterface interface {
	Handle(ctx context.Context, cepParam string) (*CEPResponse, error)
}
