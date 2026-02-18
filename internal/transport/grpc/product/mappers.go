package product

import (
	productv1 "product-catalog/gen/product/v1"
	"product-catalog/internal/app/product/queries/get_product"
	"product-catalog/internal/app/product/queries/list_products"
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
		CreatedAt:       dto.CreatedAt,
		UpdatedAt:       dto.UpdatedAt,
	}
}

func toSummaryProto(s *list_products.ProductSummary) *productv1.ProductSummaryProto {
	return &productv1.ProductSummaryProto{
		ProductId:      s.ProductID,
		Name:           s.Name,
		Category:       s.Category,
		BasePrice:      s.BasePrice,
		EffectivePrice: s.EffectivePrice,
		HasDiscount:    s.HasDiscount,
		Status:         s.Status,
	}
}
