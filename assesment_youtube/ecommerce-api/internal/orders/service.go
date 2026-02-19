package orders

import "context"

type svc struct {
	// repository
}

func NewService() Service {
	return &svc{}
}

func (s *svc) PlaceOrder(ctx context.Context, params createOrderParams) (int64, error) {
	// place the order by calling the repository to save the order in the database

	return 0, nil
}
