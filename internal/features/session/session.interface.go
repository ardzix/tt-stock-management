package auth

import (
	"StockManagementServer/internal/model"

	"github.com/google/uuid"
)

type IRepository interface {
	FindByUserId(userID uuid.UUID, session model.Session) error
	FindByToken(token string, session model.Session) error
	Create(tx interface{}, session model.Session) error
	Delete(tx interface{}, userID uuid.UUID, session model.Session) error
}
