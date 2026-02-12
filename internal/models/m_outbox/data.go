package m_outbox

import (
	"cloud.google.com/go/spanner"
	"time"
)

const TableName = "outbox_events"

type Model struct{}

func New() *Model {
	return &Model{}
}

func (m *Model) InsertMut(data map[string]interface{}) *spanner.Mutation {
	return spanner.Insert(TableName, []string{
		EventID, EventType, AggregateID, Payload, Status, CreatedAt,
	}, []interface{}{
		data[EventID], data[EventType], data[AggregateID],
		data[Payload], data[Status], data[CreatedAt],
	})
}

type Data struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	Status      string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}
