package update_product

import (
	"context"

	"cloud.google.com/go/spanner"

	"product-catalog/internal/app/product/contracts"
	"product-catalog/internal/pkg/clock"
	"product-catalog/internal/pkg/committer"
)

type Request struct {
	ProductID   string
	Name        string // empty = no change
	Description string
	Category    string // empty = no change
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

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}

	if err := product.Update(req.Name, req.Description, req.Category, it.clock.Now()); err != nil {
		return err
	}

	mutations := []*spanner.Mutation{it.repo.UpdateMut(product)}
	for _, event := range product.DomainEvents() {
		mutations = append(mutations, it.outbox.InsertMut(event))
	}

	return it.committer(ctx, mutations...)
}
