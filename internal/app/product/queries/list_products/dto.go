package list_products

// ProductSummary is a lightweight read model for list views.
type ProductSummary struct {
	ProductID      string
	Name           string
	Category       string
	BasePrice      string
	EffectivePrice string
	HasDiscount    bool
	Status         string
}

// DTO is the paginated response for a list query.
type DTO struct {
	Products []*ProductSummary
	Total    int // NOTE: total count requires a COUNT(*) query; left as a stub
}
