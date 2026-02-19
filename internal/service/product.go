package service

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/google/uuid"

	"product-catalog/internal/domain"
	"product-catalog/internal/dto"
	"product-catalog/internal/pkg/clock"
)

type ProductService struct {
	repo  domain.Repository
	clock clock.Clock
}

func New(repo domain.Repository, clk clock.Clock) *ProductService {
	return &ProductService{repo: repo, clock: clk}
}

func (s *ProductService) Create(ctx context.Context, req dto.CreateProductRequest) (string, error) {
	now := s.clock.Now()
	p := &domain.Product{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		BasePrice:   req.BasePrice,
		Status:      domain.StatusDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Insert(ctx, p); err != nil {
		return "", err
	}
	log.Printf("product created: id=%s name=%q", p.ID, p.Name)
	return p.ID, nil
}

func (s *ProductService) Update(ctx context.Context, req dto.UpdateProductRequest) error {
	p, err := s.repo.FindByID(ctx, req.ID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	p.SetName(req.Name, now)
	p.SetDescription(req.Description, now)
	p.SetCategory(req.Category, now)
	if err := s.repo.Update(ctx, p); err != nil {
		return err
	}
	log.Printf("product updated: id=%s", p.ID)
	return nil
}

func (s *ProductService) Activate(ctx context.Context, id string) error {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if err := p.Activate(s.clock.Now()); err != nil {
		return err
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return err
	}
	log.Printf("product activated: id=%s", id)
	return nil
}

func (s *ProductService) Deactivate(ctx context.Context, id string) error {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if err := p.Deactivate(s.clock.Now()); err != nil {
		return err
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return err
	}
	log.Printf("product deactivated: id=%s", id)
	return nil
}

func (s *ProductService) ApplyDiscount(ctx context.Context, req dto.ApplyDiscountRequest) error {
	p, err := s.repo.FindByID(ctx, req.ProductID)
	if err != nil {
		return err
	}
	if p.Status != domain.StatusActive {
		return dto.ErrNotActive
	}
	if !req.EndDate.After(req.StartDate) {
		return dto.ErrInvalidDiscount
	}
	now := s.clock.Now()
	if now.Before(req.StartDate) || !now.Before(req.EndDate) {
		return dto.ErrDiscountNotNow
	}
	d := &domain.Discount{
		ProductID: req.ProductID,
		Percent:   req.Percent,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		CreatedAt: now,
	}
	if err := s.repo.UpsertDiscount(ctx, d); err != nil {
		return err
	}
	log.Printf("discount applied: product_id=%s percent=%s", req.ProductID, req.Percent)
	return nil
}

func (s *ProductService) RemoveDiscount(ctx context.Context, productID string) error {
	d, err := s.repo.FindDiscount(ctx, productID)
	if err != nil {
		return err
	}
	if d == nil {
		return dto.ErrNoDiscount
	}
	if err := s.repo.DeleteDiscount(ctx, productID); err != nil {
		return err
	}
	log.Printf("discount removed: product_id=%s", productID)
	return nil
}

func (s *ProductService) Get(ctx context.Context, id string) (*dto.ProductView, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.FindDiscount(ctx, id)
	if err != nil {
		return nil, err
	}
	return toView(p, d, s.clock.Now()), nil
}

func (s *ProductService) List(ctx context.Context, req dto.ListRequest) ([]*dto.ProductView, error) {
	products, err := s.repo.List(ctx, domain.ListFilter{
		Category: req.Category,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	views := make([]*dto.ProductView, 0, len(products))
	for _, p := range products {
		d, _ := s.repo.FindDiscount(ctx, p.ID)
		views = append(views, toView(p, d, now))
	}
	return views, nil
}

func toView(p *domain.Product, d *domain.Discount, now time.Time) *dto.ProductView {
	v := &dto.ProductView{
		ID:             p.ID,
		Name:           p.Name,
		Description:    p.Description,
		Category:       p.Category,
		BasePrice:      p.BasePrice,
		EffectivePrice: p.BasePrice,
		Status:         string(p.Status),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	if d != nil && d.IsValidAt(now) {
		v.HasDiscount = true
		v.DiscountPercent = d.Percent
		v.EffectivePrice = effectivePrice(p.BasePrice, d.Percent)
	}
	return v
}

func effectivePrice(basePrice, percent string) string {
	base, ok1 := new(big.Rat).SetString(basePrice)
	pct, ok2 := new(big.Rat).SetString(percent)
	if !ok1 || !ok2 {
		return basePrice
	}
	// effective = base * (100 - pct) / 100
	multiplier := new(big.Rat).Sub(big.NewRat(100, 1), pct)
	multiplier.Quo(multiplier, big.NewRat(100, 1))
	result := new(big.Rat).Mul(base, multiplier)
	f, _ := result.Float64()
	return fmt.Sprintf("%.2f", f)
}
