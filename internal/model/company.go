package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Company struct {
	ID   uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
	Name string    `json:"name" gorm:"type:varchar(100);"`

	DeletedAt gorm.DeletedAt `json:"deleted_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func (company *Company) BeforeCreate(_ *gorm.DB) (err error) {
	if company.ID == uuid.Nil {
		company.ID = uuid.New()
	}

	return nil
}
