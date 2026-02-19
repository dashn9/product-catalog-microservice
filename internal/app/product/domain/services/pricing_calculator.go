package services

import (
	"math/big"
	"time"

	"product-catalog/internal/app/product/domain"
)

// PricingCalculator is a domain service for computing effective prices.
// Lives here (not on the aggregate) because pricing may involve multiple
// value objects and doesn't belong exclusively to Product.
type PricingCalculator struct{}

func NewPricingCalculator() *PricingCalculator { return &PricingCalculator{} }

// EffectivePrice returns the price a buyer actually pays at time t.
// If the product has no active discount, base price is returned unchanged.
func (pc *PricingCalculator) EffectivePrice(p *domain.Product, at time.Time) (*domain.Money, error) {
	d := p.Discount()
	if d == nil || !d.IsValidAt(at) {
		return p.BasePrice(), nil
	}

	base := p.BasePrice().Rat()

	// discountAmount = basePrice * percentage  (Percentage() is already a fraction e.g. 0.15 for 15%)
	discountAmount := new(big.Rat).Mul(base, d.Percentage())

	// effectivePrice = basePrice - discountAmount
	effective := new(big.Rat).Sub(base, discountAmount)

	return domain.NewMoneyFromRat(effective)
}
