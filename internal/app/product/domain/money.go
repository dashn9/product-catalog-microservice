package domain

import (
	"fmt"
	"math/big"
)

// Money is an immutable value object for monetary amounts.
// Stored as *big.Rat internally to avoid floating-point errors.
// Persisted as NUMERIC in the database.
type Money struct {
	amount *big.Rat
}

// NewMoneyFromString creates a Money from a string in numerator/denominator
// or decimal notation e.g. "1999/100" or "19.99".
func NewMoneyFromString(s string) (*Money, error) {
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, ErrInvalidMoneyFormat
	}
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

func (m *Money) Rat() *big.Rat { return new(big.Rat).Set(m.amount) }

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
