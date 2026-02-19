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
	if req.BasePrice == "" {
		return nil, status.Error(codes.InvalidArgument, "base_price is required")
	}

	id, err := h.createProduct.Execute(ctx, create_product.Request{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		BasePrice:   req.BasePrice,
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &productv1.CreateProductReply{ProductId: id}, nil
}
