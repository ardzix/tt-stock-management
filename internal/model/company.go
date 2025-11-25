package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Company struct {
	ID      uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
	Name    string    `json:"name" gorm:"type:varchar(100);"`
	PICName string    `json:"pic_name" gorm:"type:varchar(255);column:pic_name"`
	Address string    `json:"address" gorm:"type:text"`
	Email   string    `json:"email" gorm:"type:varchar(255)"`
	Logo    string    `json:"logo" gorm:"type:text"` // URL or path to logo image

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
