package domain

import "time"

// DomainEvent is captured inside the aggregate as an intent.
// The application layer enriches and stores these in the outbox.
type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

type ProductCreatedEvent struct {
	ProductID    string
	Name         string
	Category     string
	BasePriceNum int64
	BasePriceDen int64
	OccurredAtTs time.Time
}

func (e *ProductCreatedEvent) EventType() string     { return "product.created" }
func (e *ProductCreatedEvent) AggregateID() string   { return e.ProductID }
func (e *ProductCreatedEvent) OccurredAt() time.Time { return e.OccurredAtTs }

type ProductUpdatedEvent struct {
	ProductID    string
	OccurredAtTs time.Time
}

func (e *ProductUpdatedEvent) EventType() string     { return "product.updated" }
func (e *ProductUpdatedEvent) AggregateID() string   { return e.ProductID }
func (e *ProductUpdatedEvent) OccurredAt() time.Time { return e.OccurredAtTs }

type ProductActivatedEvent struct {
	ProductID    string
	OccurredAtTs time.Time
}

func (e *ProductActivatedEvent) EventType() string     { return "product.activated" }
func (e *ProductActivatedEvent) AggregateID() string   { return e.ProductID }
func (e *ProductActivatedEvent) OccurredAt() time.Time { return e.OccurredAtTs }

type ProductDeactivatedEvent struct {
	ProductID    string
	OccurredAtTs time.Time
}

func (e *ProductDeactivatedEvent) EventType() string     { return "product.deactivated" }
func (e *ProductDeactivatedEvent) AggregateID() string   { return e.ProductID }
func (e *ProductDeactivatedEvent) OccurredAt() time.Time { return e.OccurredAtTs }

type DiscountAppliedEvent struct {
	ProductID          string
	DiscountPercentNum int64
	DiscountPercentDen int64
	StartDate          time.Time
	EndDate            time.Time
	OccurredAtTs       time.Time
}

func (e *DiscountAppliedEvent) EventType() string     { return "product.discount_applied" }
func (e *DiscountAppliedEvent) AggregateID() string   { return e.ProductID }
func (e *DiscountAppliedEvent) OccurredAt() time.Time { return e.OccurredAtTs }

type DiscountRemovedEvent struct {
	ProductID    string
	OccurredAtTs time.Time
}

func (e *DiscountRemovedEvent) EventType() string     { return "product.discount_removed" }
func (e *DiscountRemovedEvent) AggregateID() string   { return e.ProductID }
func (e *DiscountRemovedEvent) OccurredAt() time.Time { return e.OccurredAtTs }
