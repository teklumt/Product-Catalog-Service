package repo

import (
	"cloud.google.com/go/spanner"
	"encoding/json"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/models/m_outbox"
	"time"
)

type OutboxRepo struct {
	model *m_outbox.Model
}

func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{
		model: m_outbox.New(),
	}
}

func (r *OutboxRepo) InsertMut(event domain.DomainEvent, metadata map[string]interface{}) *spanner.Mutation {
	payload := map[string]interface{}{
		"event":    event,
		"metadata": metadata,
	}

	payloadJSON, _ := json.Marshal(payload)

	data := map[string]interface{}{
		m_outbox.EventID:     metadata["event_id"],
		m_outbox.EventType:   event.EventType(),
		m_outbox.AggregateID: event.AggregateID(),
		m_outbox.Payload:     string(payloadJSON),
		m_outbox.Status:      "pending",
		m_outbox.CreatedAt:   time.Now(),
	}

	return r.model.InsertMut(data)
}
