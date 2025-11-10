package model

import (
	"github.com/google/uuid"
)

type Permission struct {
	ID    uuid.UUID `json:"id" gorm:"type:uuid;primarykey"`
	Name  string    `json:"name" gorm:"type:varchar(100);"`
	Key   string    `json:"key" gorm:"type:varchar(100);"`
	Group string    `json:"group" gorm:"type:varchar(100);"`
}
