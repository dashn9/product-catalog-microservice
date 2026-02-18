package domain

import (
	"math/big"
	"time"
)

// Discount is an immutable value object for a percentage-based price reduction.
// Percentage is stored as a *big.Rat (e.g. 20/100 for 20%).
type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount validates and creates a Discount.
// percentageNumerator/Denominator express the % as a fraction (e.g. 20,100 = 20%).
func NewDiscount(percentageNumerator, percentageDenominator int64, startDate, endDate time.Time) (*Discount, error) {
	if percentageDenominator == 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	pct := big.NewRat(percentageNumerator, percentageDenominator)
	if pct.Sign() <= 0 || pct.Cmp(big.NewRat(100, 1)) >= 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{percentage: pct, startDate: startDate, endDate: endDate}, nil
}

// IsValidAt returns true if the discount is active at time t.
func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && t.Before(d.endDate)
}

func (d *Discount) Percentage() *big.Rat { return new(big.Rat).Set(d.percentage) }
func (d *Discount) StartDate() time.Time { return d.startDate }
func (d *Discount) EndDate() time.Time   { return d.endDate }
