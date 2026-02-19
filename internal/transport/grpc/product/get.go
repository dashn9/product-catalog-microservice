package product

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductReply, error) {
	if err := validateGetProductRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	dto, err := h.queries.GetProduct.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}

	return &productv1.GetProductReply{Product: toProductProto(dto)}, nil
}

func validateGetProductRequest(req *productv1.GetProductRequest) error {
	if req.ProductId == "" {
		return errors.New("product_id is required")
	}
	return nil
}
