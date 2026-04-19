package domain

import (
	"time"

	"github.com/google/uuid"
)

type Item struct {
	ID          uuid.UUID
	Name        string
	SKU         string
	Quantity    int64
	Location    string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ItemHistory struct {
	ID        int64
	ItemID    uuid.UUID
	Action    string
	ActorID   string
	ActorRole Role
	ChangedAt time.Time
	OldData   []byte
	NewData   []byte
}
