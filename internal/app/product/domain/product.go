package domain

import "time"

// ProductStatus represents the product lifecycle state.
type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "draft"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusArchived ProductStatus = "archived"
)

// Field keys used with ChangeTracker.
const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldDiscount    = "discount"
	FieldStatus      = "status"
	FieldArchivedAt  = "archived_at"
)

// ChangeTracker records which fields have been mutated since load.
// The repository reads this to build targeted UPDATE mutations.
type ChangeTracker struct {
	dirty map[string]bool
}

func newChangeTracker() *ChangeTracker          { return &ChangeTracker{dirty: make(map[string]bool)} }
func (ct *ChangeTracker) MarkDirty(f string)    { ct.dirty[f] = true }
func (ct *ChangeTracker) Dirty(f string) bool   { return ct.dirty[f] }
func (ct *ChangeTracker) HasChanges() bool       { return len(ct.dirty) > 0 }

// Product is the aggregate root. All mutations go through its methods.
type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	archivedAt  *time.Time
	createdAt   time.Time
	updatedAt   time.Time

	changes *ChangeTracker
	events  []DomainEvent
}

// NewProduct creates a new product in draft status.
// ID is provided by the caller (generated in the use case) to keep the domain pure.
func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if name == "" {
		return nil, ErrProductNameRequired
	}
	if category == "" {
		return nil, ErrProductCategoryRequired
	}
	if basePrice == nil {
		return nil, ErrBasePriceRequired
	}

	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusDraft,
		createdAt:   now,
		updatedAt:   now,
		changes:     newChangeTracker(),
	}
	p.events = append(p.events, &ProductCreatedEvent{
		ProductID:    id,
		Name:         name,
		Category:     category,
		BasePriceNum: basePrice.Numerator(),
		BasePriceDen: basePrice.Denominator(),
		OccurredAtTs: now,
	})
	return p, nil
}

// Reconstitute rebuilds a product from persisted data. No events emitted.
func Reconstitute(
	id, name, description, category string,
	basePrice *Money,
	discount *Discount,
	status ProductStatus,
	archivedAt *time.Time,
	createdAt, updatedAt time.Time,
) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		archivedAt:  archivedAt,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		changes:     newChangeTracker(),
	}
}

// --- Accessors ---

func (p *Product) ID() string              { return p.id }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Category() string        { return p.category }
func (p *Product) BasePrice() *Money       { return p.basePrice }
func (p *Product) Discount() *Discount     { return p.discount }
func (p *Product) Status() ProductStatus   { return p.status }
func (p *Product) ArchivedAt() *time.Time  { return p.archivedAt }
func (p *Product) CreatedAt() time.Time    { return p.createdAt }
func (p *Product) UpdatedAt() time.Time    { return p.updatedAt }
func (p *Product) Changes() *ChangeTracker { return p.changes }
func (p *Product) DomainEvents() []DomainEvent { return p.events }

// --- Business methods ---

// Update changes mutable product fields. Empty string fields are ignored (no-op for that field).
func (p *Product) Update(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if name != "" && name != p.name {
		p.name = name
		p.changes.MarkDirty(FieldName)
	}
	if description != p.description {
		p.description = description
		p.changes.MarkDirty(FieldDescription)
	}
	if category != "" && category != p.category {
		p.category = category
		p.changes.MarkDirty(FieldCategory)
	}
	if p.changes.HasChanges() {
		p.updatedAt = now
		p.events = append(p.events, &ProductUpdatedEvent{ProductID: p.id, OccurredAtTs: now})
	}
	return nil
}

// Activate transitions the product to active.
func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}
	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductActivatedEvent{ProductID: p.id, OccurredAtTs: now})
	return nil
}

// Deactivate transitions the product to inactive.
func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status == ProductStatusInactive {
		return ErrProductAlreadyInactive
	}
	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductDeactivatedEvent{ProductID: p.id, OccurredAtTs: now})
	return nil
}

// ApplyDiscount attaches a discount. Only active products may have discounts.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if !discount.IsValidAt(now) {
		return ErrDiscountNotValidNow
	}
	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID:          p.id,
		DiscountPercentNum: discount.Percentage().Num().Int64(),
		DiscountPercentDen: discount.Percentage().Denom().Int64(),
		StartDate:          discount.StartDate(),
		EndDate:            discount.EndDate(),
		OccurredAtTs:       now,
	})
	return nil
}

// RemoveDiscount clears the current discount.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.discount == nil {
		return ErrNoActiveDiscount
	}
	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountRemovedEvent{ProductID: p.id, OccurredAtTs: now})
	return nil
}

// Archive soft-deletes the product.
func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	return nil
}
