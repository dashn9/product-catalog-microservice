package product

import (
	"context"

	"product-catalog/internal/app/product/queries/list_products"
	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsReply, error) {
	dto, err := h.listProducts.Execute(ctx, list_products.Request{
		Category: req.Category,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, mapError(err)
	}

	protos := make([]*productv1.ProductProto, 0, len(dto.Products))
	for _, s := range dto.Products {
		protos = append(protos, toSummaryProto(s))
	}

	return &productv1.ListProductsReply{Products: protos}, nil
}
