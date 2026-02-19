package repo

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"

	"product-catalog/internal/domain"
	"product-catalog/internal/dto"
)

type ProductRepo struct {
	client *spanner.Client
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

var productCols = []string{
	"product_id", "name", "description", "category",
	"base_price", "status", "created_at", "updated_at",
}

var discountCols = []string{
	"product_id", "percent", "start_date", "end_date", "created_at",
}

// --- Product ---

func (r *ProductRepo) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, "products", spanner.Key{id}, productCols)
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, dto.ErrNotFound
		}
		return nil, err
	}
	return scanProduct(row)
}

func (r *ProductRepo) Insert(ctx context.Context, p *domain.Product) error {
	m := spanner.Insert("products", productCols, []interface{}{
		p.ID, p.Name, nullString(p.Description), p.Category,
		p.BasePrice, string(p.Status), p.CreatedAt, p.UpdatedAt,
	})
	_, err := r.client.Apply(ctx, []*spanner.Mutation{m})
	return err
}

func (r *ProductRepo) Update(ctx context.Context, p *domain.Product) error {
	cols := []string{"product_id", "name", "description", "category", "base_price", "status", "updated_at"}
	m := spanner.Update("products", cols, []interface{}{
		p.ID, p.Name, nullString(p.Description), p.Category,
		p.BasePrice, string(p.Status), p.UpdatedAt,
	})
	_, err := r.client.Apply(ctx, []*spanner.Mutation{m})
	return err
}

func (r *ProductRepo) List(ctx context.Context, f domain.ListFilter) ([]*domain.Product, error) {
	stmt := spanner.Statement{
		SQL: `SELECT ` + joinCols(productCols) + `
		      FROM products
		      WHERE status = 'active'
		        AND (@category = '' OR category = @category)
		      ORDER BY created_at DESC
		      LIMIT @limit OFFSET @offset`,
		Params: map[string]interface{}{
			"category": f.Category,
			"limit":    int64(f.Limit),
			"offset":   int64(f.Offset),
		},
	}

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var products []*domain.Product
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		p, err := scanProduct(row)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

// --- Discount ---

func (r *ProductRepo) FindDiscount(ctx context.Context, productID string) (*domain.Discount, error) {
	row, err := r.client.Single().ReadRow(ctx, "discounts", spanner.Key{productID}, discountCols)
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, nil // no discount is not an error
		}
		return nil, err
	}
	d := &domain.Discount{}
	if err := row.Columns(&d.ProductID, &d.Percent, &d.StartDate, &d.EndDate, &d.CreatedAt); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *ProductRepo) UpsertDiscount(ctx context.Context, d *domain.Discount) error {
	m := spanner.InsertOrUpdate("discounts", discountCols, []interface{}{
		d.ProductID, d.Percent, d.StartDate, d.EndDate, d.CreatedAt,
	})
	_, err := r.client.Apply(ctx, []*spanner.Mutation{m})
	return err
}

func (r *ProductRepo) DeleteDiscount(ctx context.Context, productID string) error {
	m := spanner.Delete("discounts", spanner.Key{productID})
	_, err := r.client.Apply(ctx, []*spanner.Mutation{m})
	return err
}

// --- helpers ---

func scanProduct(row *spanner.Row) (*domain.Product, error) {
	var (
		id, name, category, basePrice, status string
		description                            spanner.NullString
		createdAt, updatedAt                   time.Time
	)
	if err := row.Columns(&id, &name, &description, &category, &basePrice, &status, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	return &domain.Product{
		ID:          id,
		Name:        name,
		Description: description.StringVal,
		Category:    category,
		BasePrice:   basePrice,
		Status:      domain.ProductStatus(status),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func nullString(s string) spanner.NullString {
	return spanner.NullString{StringVal: s, Valid: s != ""}
}

func joinCols(cols []string) string {
	s := ""
	for i, c := range cols {
		if i > 0 {
			s += ", "
		}
		s += c
	}
	return s
}
