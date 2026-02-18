package create_product

import (
	"context"

	"github.com/google/uuid"

	"product-catalog/internal/app/product/contracts"
	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
)

type Request struct {
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
}

type Interactor struct {
	repo      contracts.ProductRepository
	outbox    contracts.OutboxRepository
	committer *committer.Committer
	clock     clock.Clock
}

func New(
	repo contracts.ProductRepository,
	outbox contracts.OutboxRepository,
	c *committer.Committer,
	clk clock.Clock,
) *Interactor {
	return &Interactor{repo: repo, outbox: outbox, committer: c, clock: clk}
}

// Execute creates a new product and stores it alongside its outbox event atomically.
// Returns the new product ID.
func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice, err := domain.NewMoney(req.BasePriceNumerator, req.BasePriceDenominator)
	if err != nil {
		return "", err
	}

	id := uuid.New().String()

	product, err := domain.NewProduct(id, req.Name, req.Description, req.Category, basePrice, it.clock.Now())
	if err != nil {
		return "", err
	}

	plan := committer.NewPlan()
	plan.Add(it.repo.InsertMut(product))

	for _, event := range product.DomainEvents() {
		plan.Add(it.outbox.InsertMut(event))
	}

	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
