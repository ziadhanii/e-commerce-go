package products

import "context"

type Service interface {
	ListProducts(ctx context.Context) ([]string, error)
}

type svc struct{}

func NewService() Service {
	return &svc{}
}

func (s *svc) ListProducts(ctx context.Context) ([]string, error) {

	products := []string{
		"Product 1",
		"Product 2",
		"Product 3",
	}

	return products, nil
}
