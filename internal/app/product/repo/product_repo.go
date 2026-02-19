package repo

import (
	"context"
	"math/big"
	"time"

	"cloud.google.com/go/spanner"

	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/models/m_product"
)

type ProductRepo struct {
	model  *m_product.Model
	client *spanner.Client
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{model: m_product.New(), client: client}
}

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

func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	bp := p.BasePrice().Rat()
	row := m_product.Row{
		ProductID:            p.ID(),
		Name:                 p.Name(),
		Description:          spanner.NullString{StringVal: p.Description(), Valid: p.Description() != ""},
		Category:             p.Category(),
		BasePriceNumerator:   bp.Num().Int64(),
		BasePriceDenominator: bp.Denom().Int64(),
		Status:               string(p.Status()),
		CreatedAt:            p.CreatedAt(),
		UpdatedAt:            p.UpdatedAt(),
	}
	if d := p.Discount(); d != nil {
		// Store percentage as the plain value (e.g. 10.5 for 10.5%)
		pctForDB := new(big.Rat).Mul(d.Percentage(), big.NewRat(100, 1))
		row.DiscountPercent = m_product.NullNumericFromRat(pctForDB)
		row.DiscountStartDate = spanner.NullTime{Time: d.StartDate(), Valid: true}
		row.DiscountEndDate = spanner.NullTime{Time: d.EndDate(), Valid: true}
	}
	return r.model.InsertMut(row)
}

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
			pctForDB := new(big.Rat).Mul(d.Percentage(), big.NewRat(100, 1))
			fields[m_product.DiscountPercent] = m_product.NullNumericFromRat(pctForDB)
			fields[m_product.DiscountStartDate] = spanner.NullTime{Time: d.StartDate(), Valid: true}
			fields[m_product.DiscountEndDate] = spanner.NullTime{Time: d.EndDate(), Valid: true}
		} else {
			fields[m_product.DiscountPercent] = spanner.NullNumeric{Valid: false}
			fields[m_product.DiscountStartDate] = spanner.NullTime{Valid: false}
			fields[m_product.DiscountEndDate] = spanner.NullTime{Valid: false}
		}
	}

	return r.model.UpdateMut(p.ID(), fields)
}

func toAggregate(r m_product.Row) (*domain.Product, error) {
	basePrice, err := domain.NewMoneyFromRat(big.NewRat(r.BasePriceNumerator, r.BasePriceDenominator))
	if err != nil {
		return nil, err
	}

	var discount *domain.Discount
	if r.DiscountPercent.Valid && r.DiscountStartDate.Valid && r.DiscountEndDate.Valid {
		// DB stores the percentage value (e.g. 10.5); convert to fraction for domain
		rat := r.DiscountPercent.Numeric
		fraction := new(big.Rat).Quo(&rat, big.NewRat(100, 1))
		discount, err = domain.NewDiscountFromRat(fraction, r.DiscountStartDate.Time, r.DiscountEndDate.Time)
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
