package postgres

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id        uuid.UUID `gorm:"primaryKey"`
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type IdempotencyRecord struct {
	Id         uuid.UUID `gorm:"primaryKey"`
	Key        string    `gorm:"uniqueIndex"`
	Request    string
	Response   string
	StatusCode int
	CreatedAt  time.Time
}
