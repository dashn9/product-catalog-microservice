package get_product

import "time"

// DTO is the read-side output for a single product lookup.
// Prices are formatted strings (e.g. "19.99") for easy serialisation.
type DTO struct {
	ProductID       string
	Name            string
	Description     string
	Category        string
	BasePrice       string
	EffectivePrice  string
	DiscountPercent string // empty string when no active discount
	HasDiscount     bool
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	ArchivedAt      *time.Time
}
