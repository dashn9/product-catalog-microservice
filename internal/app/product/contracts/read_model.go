package contracts

import (
	"context"
	"math/big"
	"time"
)

// ProductView is the query-side read model returned by the read store.
// Queries map this into their own DTOs.
type ProductView struct {
	ProductID       string
	Name            string
	Description     string
	Category        string
	BasePrice       *big.Rat
	EffectivePrice  *big.Rat
	DiscountPercent *big.Rat // nil when no active discount
	HasDiscount     bool
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ArchivedAt      *time.Time
}

// ListFilter is the input for paginated product listing.
type ListFilter struct {
	Category string
	Limit    int32
	Offset   int32
}

// ProductReadModel is the query-side interface.
// Implementations may query Spanner directly without going through the domain.
type ProductReadModel interface {
	GetByID(ctx context.Context, id string) (*ProductView, error)
	List(ctx context.Context, filter ListFilter) ([]*ProductView, error)
}
