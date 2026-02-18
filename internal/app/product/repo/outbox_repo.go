package repo

import (
	"encoding/json"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"

	"product-catalog/internal/app/product/domain"
	"product-catalog/internal/models/m_outbox"
)

// OutboxRepo is the Spanner implementation of contracts.OutboxRepository.
type OutboxRepo struct {
	model *m_outbox.Model
}

func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{model: m_outbox.New()}
}

// InsertMut serialises the domain event to JSON and returns an INSERT mutation.
// The mutation must be included in the same commit plan as the business mutation
// to guarantee at-least-once delivery via the transactional outbox pattern.
func (r *OutboxRepo) InsertMut(event domain.DomainEvent) *spanner.Mutation {
	payload, _ := json.Marshal(event) // concrete types marshal fine via interface

	return r.model.InsertMut(m_outbox.Row{
		EventID:     uuid.New().String(),
		EventType:   event.EventType(),
		AggregateID: event.AggregateID(),
		Payload:     string(payload),
		Status:      "pending",
		CreatedAt:   event.OccurredAt(),
	})
}
