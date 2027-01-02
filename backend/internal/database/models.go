package database

import (
	"time"
	"uuid"
)

type Account struct {
	ID       uuid.UUID `gorm:"primaryKey"`
	Kind     string
	Username string
	Created  time.Time `gorm:"default:now()"`
}

type Repo struct {
	ID        uuid.UUID `gorm:"primaryKey"`
	OwnerID   uuid.UUID
	Owner     *Account `gorm:"foreignKey:OwnerID"`
	Name      string
	IsPrivate bool
	Created   time.Time `gorm:"default:now()"`
}
