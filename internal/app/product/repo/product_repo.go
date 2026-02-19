package repo

import (
	"context"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"

	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/models/m_product"
)

// ProductRepo is the Spanner implementation of contracts.ProductRepository.
type ProductRepo struct {
	model  *m_product.Model
	client *spanner.Client
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{model: m_product.New(), client: client}
}

// FindByID reads a product row from Spanner and reconstitutes the domain aggregate.
func (r *ProductRepo) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table,
		spanner.Key{id}, m_product.AllColumns)
	if err != nil {
		if spanner.ErrCode(err) == spanner.ErrCode(spanner.ToSpannerError(spanner.ErrRowNotFound)) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	var dbRow m_product.Row
	if err := row.ToStruct(&dbRow); err != nil {
		return nil, err
	}

	return toAggregate(dbRow)
}

// InsertMut returns a Spanner INSERT mutation for a new product.
func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	row := m_product.Row{
		ProductID:            p.ID(),
		Name:                 p.Name(),
		Description:          spanner.NullString{StringVal: p.Description(), Valid: p.Description() != ""},
		Category:             p.Category(),
		BasePriceNumerator:   p.BasePrice().Numerator(),
		BasePriceDenominator: p.BasePrice().Denominator(),
		Status:               string(p.Status()),
		CreatedAt:            p.CreatedAt(),
		UpdatedAt:            p.UpdatedAt(),
	}
	if d := p.Discount(); d != nil {
		row.DiscountPercent = m_product.NullNumericFromRat(d.Percentage())
		t := d.StartDate()
		row.DiscountStartDate = spanner.NullTime{Time: t, Valid: true}
		t2 := d.EndDate()
		row.DiscountEndDate = spanner.NullTime{Time: t2, Valid: true}
	}
	return r.model.InsertMut(row)
}

// UpdateMut returns a targeted Spanner UPDATE mutation based on changed fields only.
func (r *ProductRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	if !p.Changes().HasChanges() {
		return nil
	}

	fields := map[string]interface{}{
		m_product.UpdatedAt: p.UpdatedAt(),
	}

	if p.Changes().Dirty(domain.FieldName) {
		fields[m_product.Name] = p.Name()
	}
	if p.Changes().Dirty(domain.FieldDescription) {
		fields[m_product.Description] = spanner.NullString{StringVal: p.Description(), Valid: p.Description() != ""}
	}
	if p.Changes().Dirty(domain.FieldCategory) {
		fields[m_product.Category] = p.Category()
	}
	if p.Changes().Dirty(domain.FieldStatus) {
		fields[m_product.Status] = string(p.Status())
	}
	if p.Changes().Dirty(domain.FieldArchivedAt) {
		if at := p.ArchivedAt(); at != nil {
			fields[m_product.ArchivedAt] = spanner.NullTime{Time: *at, Valid: true}
		}
	}
	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			fields[m_product.DiscountPercent] = m_product.NullNumericFromRat(d.Percentage())
			fields[m_product.DiscountStartDate] = spanner.NullTime{Time: d.StartDate(), Valid: true}
			fields[m_product.DiscountEndDate] = spanner.NullTime{Time: d.EndDate(), Valid: true}
		} else {
			// Discount was removed — null out all three columns.
			fields[m_product.DiscountPercent] = spanner.NullNumeric{Valid: false}
			fields[m_product.DiscountStartDate] = spanner.NullTime{Valid: false}
			fields[m_product.DiscountEndDate] = spanner.NullTime{Valid: false}
		}
	}

	return r.model.UpdateMut(p.ID(), fields)
}

// toAggregate maps a DB row back to the domain aggregate.
func toAggregate(r m_product.Row) (*domain.Product, error) {
	basePrice, err := domain.NewMoney(r.BasePriceNumerator, r.BasePriceDenominator)
	if err != nil {
		return nil, err
	}

	var discount *domain.Discount
	if r.DiscountPercent.Valid && r.DiscountStartDate.Valid && r.DiscountEndDate.Valid {
		rat := r.DiscountPercent.Numeric
		// Convert from 0-100 range stored as NUMERIC back to a fraction.
		// NOTE: Spanner NUMERIC stores the actual percentage value (e.g. 20.00),
		// so we normalise by dividing by 100 to get a ratio for big.Rat arithmetic.
		pctFraction := new(big.Rat).Quo(&rat, big.NewRat(100, 1))
		num := pctFraction.Num().Int64()
		den := pctFraction.Denom().Int64()
		discount, err = domain.NewDiscount(num, den, r.DiscountStartDate.Time, r.DiscountEndDate.Time)
		if err != nil {
			return nil, err
		}
	}

	var archivedAt *time.Time
	if r.ArchivedAt.Valid {
		t := r.ArchivedAt.Time
		archivedAt = &t
	}

	desc := ""
	if r.Description.Valid {
		desc = r.Description.StringVal
	}

	return domain.Reconstitute(
		r.ProductID, r.Name, desc, r.Category,
		basePrice, discount,
		domain.ProductStatus(r.Status),
		archivedAt,
		r.CreatedAt, r.UpdatedAt,
	), nil
}
