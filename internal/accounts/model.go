package accounts

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID        uuid.UUID
	OwnerID   uuid.UUID
	Currency  string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AccountResponse struct {
	ID        uuid.UUID `json:"id"`
	OwnerID   uuid.UUID `json:"owner_id"`
	Currency  string    `json:"currency"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}
