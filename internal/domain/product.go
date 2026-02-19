package domain

import (
	"time"

	"product-catalog/internal/dto"
)

type ProductStatus string

const (
	StatusDraft    ProductStatus = "draft"
	StatusActive   ProductStatus = "active"
	StatusInactive ProductStatus = "inactive"
)

type Product struct {
	ID          string
	Name        string
	Description string
	Category    string
	BasePrice   string
	Status      ProductStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (p *Product) Activate(now time.Time) error {
	if p.Status == StatusActive {
		return dto.ErrAlreadyActive
	}
	p.Status = StatusActive
	p.UpdatedAt = now
	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.Status == StatusInactive {
		return dto.ErrAlreadyInactive
	}
	p.Status = StatusInactive
	p.UpdatedAt = now
	return nil
}

func (p *Product) SetName(v string, now time.Time) {
	if v == p.Name {
		return
	}
	p.Name = v
	p.UpdatedAt = now
}

func (p *Product) SetDescription(v string, now time.Time) {
	if v == p.Description {
		return
	}
	p.Description = v
	p.UpdatedAt = now
}

func (p *Product) SetCategory(v string, now time.Time) {
	if v == p.Category {
		return
	}
	p.Category = v
	p.UpdatedAt = now
}
