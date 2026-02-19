package m_product

import (
	"math/big"
	"time"

	"cloud.google.com/go/spanner"
)


// Row is the DB representation of a product row.
type Row struct {
	ProductID         string              `spanner:"product_id"`
	Name              string              `spanner:"name"`
	Description       spanner.NullString  `spanner:"description"`
	Category          string              `spanner:"category"`
	BasePriceNumerator   int64 `spanner:"base_price_numerator"`
	BasePriceDenominator int64 `spanner:"base_price_denominator"`
	DiscountPercent   spanner.NullNumeric `spanner:"discount_percent"`
	DiscountStartDate spanner.NullTime    `spanner:"discount_start_date"`
	DiscountEndDate   spanner.NullTime    `spanner:"discount_end_date"`
	Status            string              `spanner:"status"`
	CreatedAt         time.Time           `spanner:"created_at"`
	UpdatedAt         time.Time           `spanner:"updated_at"`
	ArchivedAt        spanner.NullTime    `spanner:"archived_at"`
}

type Model struct{}

func New() *Model { return &Model{} }

func (m *Model) InsertMut(r Row) *spanner.Mutation {
	cols := []string{
		ProductID, Name, Description, Category,
		BasePriceNumerator, BasePriceDenominator, Status, CreatedAt, UpdatedAt,
	}
	vals := []interface{}{
		r.ProductID, r.Name, r.Description, r.Category,
		r.BasePriceNumerator, r.BasePriceDenominator, r.Status, r.CreatedAt, r.UpdatedAt,
	}
	if r.DiscountPercent.Valid {
		cols = append(cols, DiscountPercent, DiscountStartDate, DiscountEndDate)
		vals = append(vals, r.DiscountPercent, r.DiscountStartDate, r.DiscountEndDate)
	}
	return spanner.Insert(Table, cols, vals)
}

func (m *Model) UpdateMut(id string, fields map[string]interface{}) *spanner.Mutation {
	cols := []string{ProductID}
	vals := []interface{}{id}
	for col, val := range fields {
		cols = append(cols, col)
		vals = append(vals, val)
	}
	return spanner.Update(Table, cols, vals)
}

// NullNumericFromRat converts *big.Rat to a valid NullNumeric.
func NullNumericFromRat(r *big.Rat) spanner.NullNumeric {
	if r == nil {
		return spanner.NullNumeric{Valid: false}
	}
	return spanner.NullNumeric{Numeric: *r, Valid: true}
}
