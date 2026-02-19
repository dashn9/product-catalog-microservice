package list_products

import (
	"context"

	"product-catalog/internal/app/product/contracts"
	"product-catalog/internal/app/product/queries/get_product"
)

type Request struct {
	Category string
	Limit    int32
	Offset   int32
}

type Query struct {
	readModel contracts.ProductReadModel
}

func New(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

func (q *Query) Execute(ctx context.Context, req Request) (*DTO, error) {
	if req.Limit == 0 {
		req.Limit = 20
	}

	views, err := q.readModel.List(ctx, contracts.ListFilter{
		Category: req.Category,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, err
	}

	products := make([]*get_product.DTO, 0, len(views))
	for _, v := range views {
		dto := &get_product.DTO{
			ProductID:      v.ProductID,
			Name:           v.Name,
			Description:    v.Description,
			Category:       v.Category,
			HasDiscount:    v.HasDiscount,
			Status:         v.Status,
			CreatedAt:      v.CreatedAt,
			UpdatedAt:      v.UpdatedAt,
			ArchivedAt:     v.ArchivedAt,
		}
		if v.BasePrice != nil {
			dto.BasePrice = v.BasePrice.FloatString(2)
		}
		if v.EffectivePrice != nil {
			dto.EffectivePrice = v.EffectivePrice.FloatString(2)
		}
		if v.DiscountPercent != nil {
			dto.DiscountPercent = v.DiscountPercent.FloatString(2)
		}
		products = append(products, dto)
	}

	return &DTO{Products: products}, nil
}
