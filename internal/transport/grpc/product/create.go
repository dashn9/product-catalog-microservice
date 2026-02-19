package product

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"product-catalog/internal/app/product/usecases/create_product"
	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductReply, error) {
	if err := validateCreateProductRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	productID, err := h.commands.CreateProduct.Execute(ctx, mapToCreateProductRequest(req))
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.CreateProductReply{ProductId: productID}, nil
}

func validateCreateProductRequest(req *productv1.CreateProductRequest) error {
	if req.Name == "" {
		return errors.New("name is required")
	}
	if req.Category == "" {
		return errors.New("category is required")
	}
	if req.BasePriceNumerator <= 0 {
		return errors.New("base_price_numerator must be > 0")
	}
	if req.BasePriceDenominator <= 0 {
		return errors.New("base_price_denominator must be > 0")
	}
	return nil
}

func mapToCreateProductRequest(req *productv1.CreateProductRequest) create_product.Request {
	return create_product.Request{
		Name:                 req.Name,
		Description:          req.Description,
		Category:             req.Category,
		BasePriceNumerator:   req.BasePriceNumerator,
		BasePriceDenominator: req.BasePriceDenominator,
	}
}
