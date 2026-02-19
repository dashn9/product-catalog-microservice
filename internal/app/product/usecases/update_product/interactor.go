package update_product

import (
	"context"
	"log"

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

	now := it.clock.Now()
	if req.Name != "" {
		if err := product.SetName(req.Name, now); err != nil {
			return err
		}
	}
	if err := product.SetDescription(req.Description, now); err != nil {
		return err
	}
	if req.Category != "" {
		if err := product.SetCategory(req.Category, now); err != nil {
			return err
		}
	}

	// UpdateMut returns nil when no fields changed (all Set* calls were no-ops).
	// Guard against passing a nil mutation to the committer which would panic.
	var mutations []*spanner.Mutation
	if m := it.repo.UpdateMut(product); m != nil {
		mutations = append(mutations, m)
	}
	for _, event := range product.DomainEvents() {
		mutations = append(mutations, it.outbox.InsertMut(event))
	}

	if err := it.committer(ctx, mutations...); err != nil {
		return err
	}
	log.Printf("product updated: id=%s", req.ProductID)
	return nil
}
