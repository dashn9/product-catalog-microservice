package domain

import (
	"fmt"
	"math/big"
)

// Money is an immutable value object for monetary amounts.
// Stored as *big.Rat internally to avoid floating-point errors.
// Persisted in Spanner as numerator + denominator (two INT64 columns).
type Money struct {
	amount *big.Rat
}

// NewMoney creates a Money from numerator/denominator. e.g. (1999, 100) = $19.99
func NewMoney(numerator, denominator int64) (*Money, error) {
	if denominator == 0 {
		return nil, ErrInvalidMoneyDenominator
	}
	r := big.NewRat(numerator, denominator)
	if r.Sign() < 0 {
		return nil, ErrNegativeMoneyAmount
	}
	return &Money{amount: r}, nil
}

func NewMoneyFromRat(r *big.Rat) (*Money, error) {
	if r.Sign() < 0 {
		return nil, ErrNegativeMoneyAmount
	}
	return &Money{amount: new(big.Rat).Set(r)}, nil
}

func (m *Money) Numerator() int64   { return m.amount.Num().Int64() }
func (m *Money) Denominator() int64 { return m.amount.Denom().Int64() }
func (m *Money) Rat() *big.Rat      { return new(big.Rat).Set(m.amount) }

func (m *Money) String() string {
	f, _ := m.amount.Float64()
	return fmt.Sprintf("%.2f", f)
}

func (m *Money) Equal(other *Money) bool {
	if other == nil {
		return false
	}
	return m.amount.Cmp(other.amount) == 0
}
