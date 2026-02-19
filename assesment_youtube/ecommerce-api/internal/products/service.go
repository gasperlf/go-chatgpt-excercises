package products

import "context"

type Service interface {
	ListProducts(context.Context) error
}

type svc struct {
	// repository
}

func NewService() Service {
	return &svc{}
}

func (s *svc) ListProducts(ctx context.Context) error {
	// call the repository to get the list of products

	return nil
}
