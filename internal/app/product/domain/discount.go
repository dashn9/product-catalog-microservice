package domain

import (
	"fmt"
	"math/big"
	"time"
)

// Discount is an immutable value object for a percentage-based price reduction.
// Percentage is stored internally as a fraction (e.g. 0.105 for 10.5%).
type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

// NewDiscountFromString validates and creates a Discount.
// pctStr is the percentage as a decimal string e.g. "10.5" for 10.5%.
func NewDiscountFromString(pctStr string, startDate, endDate time.Time) (*Discount, error) {
	f, ok := new(big.Float).SetPrec(256).SetString(pctStr)
	if !ok {
		return nil, ErrInvalidDiscountPercentage
	}
	pct, _ := f.Rat(nil)
	if pct.Sign() <= 0 || pct.Cmp(big.NewRat(100, 1)) >= 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	fraction := new(big.Rat).Quo(pct, big.NewRat(100, 1))
	return &Discount{percentage: fraction, startDate: startDate, endDate: endDate}, nil
}

// NewDiscountFromRat creates a Discount from an already-divided fraction (e.g. 0.105 for 10.5%).
// Used when reconstituting from storage.
func NewDiscountFromRat(fraction *big.Rat, startDate, endDate time.Time) (*Discount, error) {
	if fraction.Sign() <= 0 || fraction.Cmp(big.NewRat(1, 1)) >= 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{percentage: new(big.Rat).Set(fraction), startDate: startDate, endDate: endDate}, nil
}

// IsValidAt returns true if the discount is active at time t.
func (d *Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && t.Before(d.endDate)
}

func (d *Discount) Percentage() *big.Rat { return new(big.Rat).Set(d.percentage) }
func (d *Discount) StartDate() time.Time { return d.startDate }
func (d *Discount) EndDate() time.Time   { return d.endDate }

// PercentageString returns the percentage as a human-readable string e.g. "10.5".
func (d *Discount) PercentageString() string {
	pct := new(big.Rat).Mul(d.percentage, big.NewRat(100, 1))
	f, _ := pct.Float64()
	return fmt.Sprintf("%g", f)
}
