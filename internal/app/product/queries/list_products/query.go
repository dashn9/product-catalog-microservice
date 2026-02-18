package list_products

import (
	"context"

	"product-catalog/internal/app/product/contracts"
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

	summaries := make([]*ProductSummary, 0, len(views))
	for _, v := range views {
		s := &ProductSummary{
			ProductID:   v.ProductID,
			Name:        v.Name,
			Category:    v.Category,
			HasDiscount: v.HasDiscount,
			Status:      v.Status,
		}
		if v.BasePrice != nil {
			s.BasePrice = v.BasePrice.FloatString(2)
		}
		if v.EffectivePrice != nil {
			s.EffectivePrice = v.EffectivePrice.FloatString(2)
		}
		summaries = append(summaries, s)
	}

	return &DTO{Products: summaries}, nil
}
