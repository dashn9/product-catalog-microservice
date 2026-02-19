package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"product-catalog/internal/app/product/usecases/create_product"
	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductReply, error) {
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.Category == "" {
		return nil, status.Error(codes.InvalidArgument, "category is required")
	}
	if req.BasePriceDenominator == 0 {
		return nil, status.Error(codes.InvalidArgument, "base_price_denominator cannot be zero")
	}

	id, err := h.createProduct.Execute(ctx, create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   req.BasePriceNumerator,
		BasePriceDenominator: req.BasePriceDenominator,
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &productv1.CreateProductReply{ProductId: id}, nil
}
