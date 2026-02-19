package contracts

import (
	"context"

	"cloud.google.com/go/spanner"

	"product-catalog/internal/app/product/domain"
)

type ProductRepository interface {
	FindByID(ctx context.Context, id string) (*domain.Product, error)
	InsertMut(p *domain.Product) *spanner.Mutation
	UpdateMut(p *domain.Product) *spanner.Mutation
}

// OutboxRepository stores domain events in the transactional outbox.
type OutboxRepository interface {
	InsertMut(event domain.DomainEvent) *spanner.Mutation
}
