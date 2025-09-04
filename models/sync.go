package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SyncToken struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	UserID     string    `json:"user_id" gorm:"not null"`
	Token      string    `json:"token" gorm:"unique;not null"`
	DeviceName string    `json:"device_name"`
	LastSync   time.Time `json:"last_sync"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *SyncToken) BeforeCreate(tx *gorm.DB) error {
	s.ID = uuid.New().String()
	s.Token = uuid.New().String()
	s.CreatedAt = time.Now()
	s.LastSync = time.Now()
	return nil
}
