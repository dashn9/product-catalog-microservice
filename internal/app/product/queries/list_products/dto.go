package list_products

import "product-catalog/internal/app/product/queries/get_product"

// NOTE: in production a dedicated ProductSummary DTO (subset of fields) is
// recommended here to avoid over-fetching on list endpoints.

// DTO is the paginated response for a list query.
type DTO struct {
	Products []*get_product.DTO
	Total    int // NOTE: total count requires a COUNT(*) query; left as a stub
}
