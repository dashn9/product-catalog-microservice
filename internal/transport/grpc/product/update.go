package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	productv1 "product-catalog/proto/product/v1/pb"
	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/deactivate_product"
	"product-catalog/internal/app/product/usecases/remove_discount"
	"product-catalog/internal/app/product/usecases/update_product"
)

func (h *Handler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	err := h.updateProduct.Execute(ctx, update_product.Request{
		ProductID:   req.ProductId,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &productv1.UpdateProductReply{}, nil
}

func (h *Handler) ActivateProduct(ctx context.Context, req *productv1.ActivateProductRequest) (*productv1.ActivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.activateProduct.Execute(ctx, activate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapError(err)
	}

	return &productv1.ActivateProductReply{}, nil
}

func (h *Handler) DeactivateProduct(ctx context.Context, req *productv1.DeactivateProductRequest) (*productv1.DeactivateProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.deactivateProduct.Execute(ctx, deactivate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapError(err)
	}

	return &productv1.DeactivateProductReply{}, nil
}

func (h *Handler) ApplyDiscount(ctx context.Context, req *productv1.ApplyDiscountRequest) (*productv1.ApplyDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}
	if req.PercentDenominator == 0 {
		return nil, status.Error(codes.InvalidArgument, "percent_denominator cannot be zero")
	}

	err := h.applyDiscount.Execute(ctx, apply_discount.Request{
		ProductID:          req.ProductId,
		PercentNumerator:   req.PercentNumerator,
		PercentDenominator: req.PercentDenominator,
		StartDate:          req.StartDate.AsTime(),
		EndDate:            req.EndDate.AsTime(),
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &productv1.ApplyDiscountReply{}, nil
}

func (h *Handler) RemoveDiscount(ctx context.Context, req *productv1.RemoveDiscountRequest) (*productv1.RemoveDiscountReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	if err := h.removeDiscount.Execute(ctx, remove_discount.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapError(err)
	}

	return &productv1.RemoveDiscountReply{}, nil
}
