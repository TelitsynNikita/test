package domain

import (
	"time"

	"github.com/google/uuid"
)

type Machine struct {
	ID        uuid.UUID
	Host      string
	User      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Script struct {
	ID        uuid.UUID
	MachineID uuid.UUID
	Name      string
	Path      string
	Template  string
	User      string
	CreatedAt time.Time
}

type Event struct {
	ID        uuid.UUID
	ScriptID  uuid.UUID
	User      string
	Action    string
	OccurredAt time.Time
	CreatedAt time.Time
}

type CreateRequest struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
	Template string `json:"template"`
}

type CreateResponse struct {
	ScriptID   uuid.UUID `json:"script_id"`
	ScriptPath string    `json:"script_path"`
	CreatedAt  time.Time `json:"created_at"`
}

type CallbackRequest struct {
	User   string    `json:"user"`
	Script string    `json:"script"`
	Action string    `json:"action"`
	Time   time.Time `json:"time"`
}
