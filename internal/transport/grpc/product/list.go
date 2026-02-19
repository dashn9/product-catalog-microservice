package product

import (
	"context"

	"product-catalog/internal/app/product/queries/list_products"
	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsReply, error) {
	dto, err := h.queries.ListProducts.Execute(ctx, mapToListProductsRequest(req))
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	protos := make([]*productv1.ProductProto, 0, len(dto.Products))
	for _, p := range dto.Products {
		protos = append(protos, toProductProto(p))
	}

	return &productv1.ListProductsReply{Products: protos}, nil
}

func mapToListProductsRequest(req *productv1.ListProductsRequest) list_products.Request {
	return list_products.Request{
		Category: req.Category,
		Limit:    req.Limit,
		Offset:   req.Offset,
	}
}
