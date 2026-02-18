package get_product

import (
	"context"

	"product-catalog/internal/app/product/contracts"
)

type Query struct {
	readModel contracts.ProductReadModel
}

func New(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

func (q *Query) Execute(ctx context.Context, productID string) (*DTO, error) {
	view, err := q.readModel.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	dto := &DTO{
		ProductID:   view.ProductID,
		Name:        view.Name,
		Description: view.Description,
		Category:    view.Category,
		BasePrice:   ratToString(view.BasePrice),
		Status:      view.Status,
		CreatedAt:   view.CreatedAt,
		UpdatedAt:   view.UpdatedAt,
		ArchivedAt:  view.ArchivedAt,
		HasDiscount: view.HasDiscount,
	}

	if view.EffectivePrice != nil {
		dto.EffectivePrice = ratToString(view.EffectivePrice)
	}
	if view.DiscountPercent != nil {
		dto.DiscountPercent = ratToString(view.DiscountPercent)
	}

	return dto, nil
}

// ratToString formats a *big.Rat as a 2-decimal-place string (e.g. "19.99").
func ratToString(r interface{ FloatString(int) string }) string {
	return r.FloatString(2)
}
