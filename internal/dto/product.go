package dto

import "time"

type CreateProductRequest struct {
	Name        string
	Description string
	Category    string
	BasePrice   string // decimal string e.g. "19.99"
}

type UpdateProductRequest struct {
	ID          string
	Name        string
	Description string
	Category    string
}

type ApplyDiscountRequest struct {
	ProductID string
	Percent   string // decimal percentage e.g. "10.5" for 10.5%
	StartDate time.Time
	EndDate   time.Time
}

type ListRequest struct {
	Category string
	Limit    int32
	Offset   int32
}

type ProductView struct {
	ID              string
	Name            string
	Description     string
	Category        string
	BasePrice       string
	EffectivePrice  string
	HasDiscount     bool
	DiscountPercent string
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
