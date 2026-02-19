package create_product

import (
	"context"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"

	"product-catalog/internal/app/product/contracts"
	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
)

type Request struct {
	Name        string
	Description string
	Category    string
	BasePrice   string // decimal string e.g. "19.99"
}

type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer committer.Committer
	clock     clock.Clock
}

func New(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	c committer.Committer,
	clk clock.Clock,
) *Interactor {
	return &Interactor{repo: repo, outbox: outbox, committer: c, clock: clk}
}

// Execute creates a new product and stores it alongside its outbox event atomically.
// Returns the new product ID.
func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice, err := domain.NewMoneyFromString(req.BasePrice)
	if err != nil {
		return "", err
	}

	id := uuid.New().String()

	product, err := domain.NewProduct(id, req.Name, req.Description, req.Category, basePrice, it.clock.Now())
	if err != nil {
		return "", err
	}

	mutations := []*spanner.Mutation{it.repo.InsertMut(product)}
	for _, event := range product.DomainEvents() {
		mutations = append(mutations, it.outbox.InsertMut(event))
	}

	if err := it.committer(ctx, mutations...); err != nil {
		return "", err
	}

	return product.ID(), nil
}
