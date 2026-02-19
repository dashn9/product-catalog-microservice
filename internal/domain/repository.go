package domain

import "context"

// Repository is the single persistence contract for the product domain.
// The concrete implementation lives in the repo package.
type Repository interface {
	FindByID(ctx context.Context, id string) (*Product, error)
	Insert(ctx context.Context, p *Product) error
	Update(ctx context.Context, p *Product) error
	List(ctx context.Context, req ListFilter) ([]*Product, error)

	FindDiscount(ctx context.Context, productID string) (*Discount, error)
	UpsertDiscount(ctx context.Context, d *Discount) error
	DeleteDiscount(ctx context.Context, productID string) error
}

type ListFilter struct {
	Category string
	Limit    int32
	Offset   int32
}
