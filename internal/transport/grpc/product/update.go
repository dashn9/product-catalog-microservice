package product

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"product-catalog/internal/app/product/usecases/activate_product"
	"product-catalog/internal/app/product/usecases/apply_discount"
	"product-catalog/internal/app/product/usecases/deactivate_product"
	"product-catalog/internal/app/product/usecases/remove_discount"
	"product-catalog/internal/app/product/usecases/update_product"
	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductReply, error) {
	if err := validateUpdateProductRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.UpdateProduct.Execute(ctx, mapToUpdateProductRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.UpdateProductReply{}, nil
}

func validateUpdateProductRequest(req *productv1.UpdateProductRequest) error {
	if req.ProductId == "" {
		return errors.New("product_id is required")
	}
	return nil
}

func mapToUpdateProductRequest(req *productv1.UpdateProductRequest) update_product.Request {
	return update_product.Request{
		ProductID:   req.ProductId,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}
}

func (h *Handler) ActivateProduct(ctx context.Context, req *productv1.ActivateProductRequest) (*productv1.ActivateProductReply, error) {
	if err := validateActivateProductRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.ActivateProduct.Execute(ctx, mapToActivateProductRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.ActivateProductReply{}, nil
}

func validateActivateProductRequest(req *productv1.ActivateProductRequest) error {
	if req.ProductId == "" {
		return errors.New("product_id is required")
	}
	return nil
}

func mapToActivateProductRequest(req *productv1.ActivateProductRequest) activate_product.Request {
	return activate_product.Request{ProductID: req.ProductId}
}

func (h *Handler) DeactivateProduct(ctx context.Context, req *productv1.DeactivateProductRequest) (*productv1.DeactivateProductReply, error) {
	if err := validateDeactivateProductRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.DeactivateProduct.Execute(ctx, mapToDeactivateProductRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.DeactivateProductReply{}, nil
}

func validateDeactivateProductRequest(req *productv1.DeactivateProductRequest) error {
	if req.ProductId == "" {
		return errors.New("product_id is required")
	}
	return nil
}

func mapToDeactivateProductRequest(req *productv1.DeactivateProductRequest) deactivate_product.Request {
	return deactivate_product.Request{ProductID: req.ProductId}
}

func (h *Handler) ApplyDiscount(ctx context.Context, req *productv1.ApplyDiscountRequest) (*productv1.ApplyDiscountReply, error) {
	if err := validateApplyDiscountRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.ApplyDiscount.Execute(ctx, mapToApplyDiscountRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.ApplyDiscountReply{}, nil
}

func validateApplyDiscountRequest(req *productv1.ApplyDiscountRequest) error {
	var errs []string
	if req.ProductId == "" {
		errs = append(errs, "product_id is required")
	}
	if req.DiscountPercent == "" {
		errs = append(errs, "discount_percent is required")
	}
	if req.StartDate == nil {
		errs = append(errs, "start_date is required")
	}
	if req.EndDate == nil {
		errs = append(errs, "end_date is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, ", "))
	}
	return nil
}

func mapToApplyDiscountRequest(req *productv1.ApplyDiscountRequest) apply_discount.Request {
	return apply_discount.Request{
		ProductID:       req.ProductId,
		DiscountPercent: req.DiscountPercent,
		StartDate:       req.StartDate.AsTime(),
		EndDate:         req.EndDate.AsTime(),
	}
}

func (h *Handler) RemoveDiscount(ctx context.Context, req *productv1.RemoveDiscountRequest) (*productv1.RemoveDiscountReply, error) {
	if err := validateRemoveDiscountRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := h.commands.RemoveDiscount.Execute(ctx, mapToRemoveDiscountRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.RemoveDiscountReply{}, nil
}

func validateRemoveDiscountRequest(req *productv1.RemoveDiscountRequest) error {
	if req.ProductId == "" {
		return errors.New("product_id is required")
	}
	return nil
}

func mapToRemoveDiscountRequest(req *productv1.RemoveDiscountRequest) remove_discount.Request {
	return remove_discount.Request{ProductID: req.ProductId}
}
