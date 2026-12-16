package dto

import (
	"encoding/json"
	"time"
)

type OutboxMessage struct {
	EventID   string          `db:"event_id"`
	OrderID   string          `db:"order_id"`
	Topic     string          `db:"topic"`
	Payload   json.RawMessage `db:"payload"`
	CreatedAt time.Time       `db:"created_at"`
}
