package contracts

import (
	"context"

	"cloud.google.com/go/spanner"

	"product-catalog/internal/app/product/domain"
)

// ProductRepository defines the write-side interface.
// Methods return mutations — they never apply them.
// The use case owns the commit plan and decides when to apply.
type ProductRepository interface {
	FindByID(ctx context.Context, id string) (*domain.Product, error)
	InsertMut(p *domain.Product) *spanner.Mutation
	UpdateMut(p *domain.Product) *spanner.Mutation
}

// OutboxRepository stores domain events in the transactional outbox.
type OutboxRepository interface {
	InsertMut(event domain.DomainEvent) *spanner.Mutation
}
