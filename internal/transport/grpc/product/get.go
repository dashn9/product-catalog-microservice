package product

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	productv1 "product-catalog/proto/product/v1/pb"
)

func (h *Handler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductReply, error) {
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	dto, err := h.getProduct.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, mapError(err)
	}

	return &productv1.GetProductReply{Product: toProductProto(dto)}, nil
}
