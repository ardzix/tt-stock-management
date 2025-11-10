package helper

import (
	"gorm.io/gorm"
)

func BeginTx(db *gorm.DB) (interface{}, error) {
	tx := db.Begin()
	return tx, tx.Error
}

func Commit(tx interface{}) error {
	db := tx.(*gorm.DB)
	return db.Commit().Error
}

func Rollback(tx interface{}) error {
	db := tx.(*gorm.DB)
	return db.Rollback().Error
}
