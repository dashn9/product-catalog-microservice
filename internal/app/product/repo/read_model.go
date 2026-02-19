package repo

import (
	"context"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"

	"product-catalog/internal/app/product/contracts"
	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/app/product/domain/services"
	"product-catalog/internal/models/m_product"
	"product-catalog/internal/pkg/clock"
)

// SpannerReadModel implements contracts.ProductReadModel.
// It queries Spanner directly, bypassing the domain, for read-optimised paths.
type SpannerReadModel struct {
	client  *spanner.Client
	pricing *services.PricingCalculator
	clock   clock.Clock
}

func NewReadModel(client *spanner.Client, clk clock.Clock) *SpannerReadModel {
	return &SpannerReadModel{
		client:  client,
		pricing: services.NewPricingCalculator(),
		clock:   clk,
	}
}

func (rm *SpannerReadModel) GetByID(ctx context.Context, id string) (*contracts.ProductView, error) {
	row, err := rm.client.Single().ReadRow(ctx, m_product.Table,
		spanner.Key{id}, m_product.AllColumns)
	if err != nil {
		if spanner.ErrCode(err) == spanner.ErrCode(spanner.ToSpannerError(spanner.ErrRowNotFound)) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var dbRow m_product.Row
	if err := row.ToStruct(&dbRow); err != nil {
		return nil, err
	}

	return rm.toView(dbRow, rm.clock.Now())
}

func (rm *SpannerReadModel) List(ctx context.Context, f contracts.ListFilter) ([]*contracts.ProductView, error) {
	stmt := spanner.Statement{
		SQL: `SELECT ` + joinColumns(m_product.AllColumns) + `
		      FROM ` + m_product.Table + `
		      WHERE (@category = '' OR category = @category)
		      ORDER BY created_at DESC
		      LIMIT @limit OFFSET @offset`,
		Params: map[string]interface{}{
			"category": f.Category,
			"limit":    int64(f.Limit),
			"offset":   int64(f.Offset),
		},
	}

	iter := rm.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	now := rm.clock.Now()
	var views []*contracts.ProductView

	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var dbRow m_product.Row
		if err := row.ToStruct(&dbRow); err != nil {
			return nil, err
		}
		view, err := rm.toView(dbRow, now)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}

	return views, nil
}

// toView maps a DB row to a ProductView and computes the effective price.
func (rm *SpannerReadModel) toView(r m_product.Row, now time.Time) (*contracts.ProductView, error) {
	aggregate, err := toAggregate(r) // reuse the repo helper
	if err != nil {
		return nil, err
	}

	effectivePrice, err := rm.pricing.EffectivePrice(aggregate, now)
	if err != nil {
		return nil, err
	}

	view := &contracts.ProductView{
		ProductID:      r.ProductID,
		Name:           r.Name,
		Category:       r.Category,
		BasePrice:      aggregate.BasePrice().Rat(),
		EffectivePrice: effectivePrice.Rat(),
		Status:         r.Status,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}

	if r.Description.Valid {
		view.Description = r.Description.StringVal
	}
	if r.ArchivedAt.Valid {
		t := r.ArchivedAt.Time
		view.ArchivedAt = &t
	}
	if d := aggregate.Discount(); d != nil && d.IsValidAt(now) {
		view.HasDiscount = true
		pct := new(big.Rat).Mul(d.Percentage(), big.NewRat(100, 1))
		view.DiscountPercent = pct
	}

	return view, nil
}

func joinColumns(cols []string) string {
	result := ""
	for i, c := range cols {
		if i > 0 {
			result += ", "
		}
		result += c
	}
	return result
}
