package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Session struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	CompanyID uuid.UUID `json:"company_id" gorm:"type:uuid"`
	Token     string    `json:"token" gorm:"type:text;not null"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (sess *Session) BeforeCreate(_ *gorm.DB) (err error) {
	if sess.ID == uuid.Nil {
		sess.ID = uuid.New()
	}

	return nil
}
