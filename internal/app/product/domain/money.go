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

// NewMoneyFromString creates a Money from a decimal string e.g. "19.99".
func NewMoneyFromString(s string) (*Money, error) {
	f, ok := new(big.Float).SetPrec(256).SetString(s)
	if !ok {
		return nil, ErrInvalidMoneyFormat
	}
	r, _ := f.Rat(nil)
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
