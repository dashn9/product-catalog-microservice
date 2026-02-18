package m_outbox

import (
	"time"

	"cloud.google.com/go/spanner"
)

type Row struct {
	EventID     string    `spanner:"event_id"`
	EventType   string    `spanner:"event_type"`
	AggregateID string    `spanner:"aggregate_id"`
	Payload     string    `spanner:"payload"` // JSON string
	Status      string    `spanner:"status"`
	CreatedAt   time.Time `spanner:"created_at"`
}

type Model struct{}

func New() *Model { return &Model{} }

func (m *Model) InsertMut(r Row) *spanner.Mutation {
	return spanner.Insert(Table,
		[]string{EventID, EventType, AggregateID, Payload, Status, CreatedAt},
		[]interface{}{r.EventID, r.EventType, r.AggregateID, r.Payload, r.Status, r.CreatedAt},
	)
}
