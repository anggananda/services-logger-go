package models

import (
	"time"

	"github.com/gocql/gocql"
)

type UserLog struct {
	ID        gocql.UUID `json:"id"`
	UserID    string     `json:"user_id"`
	Action    string     `json:"action"`
	CreatedAt time.Time  `json:"created_at"`
}
