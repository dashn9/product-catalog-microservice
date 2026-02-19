package product

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"product-catalog/internal/app/product/queries/get_product"
	productv1 "product-catalog/proto/product/v1/pb"
)

func toProductProto(dto *get_product.DTO) *productv1.ProductProto {
	return &productv1.ProductProto{
		ProductId:       dto.ProductID,
		Name:            dto.Name,
		Description:     dto.Description,
		Category:        dto.Category,
		BasePrice:       dto.BasePrice,
		EffectivePrice:  dto.EffectivePrice,
		DiscountPercent: dto.DiscountPercent,
		HasDiscount:     dto.HasDiscount,
		Status:          dto.Status,
		CreatedAt:       timestamppb.New(dto.CreatedAt),
		UpdatedAt:       timestamppb.New(dto.UpdatedAt),
	}
}
