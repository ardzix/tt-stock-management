package config

import (
	"fmt"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB
var sqliteDB *gorm.DB

func InitDatabase() {
	var err error
	conf := GetDatabase()
	appConf := GetApp()

	logType := logger.Error
	if appConf.Env == "local" {
		logType = logger.Info
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s TimeZone=%s",
		conf.Host, conf.Username, conf.Password, conf.Database, conf.Port, conf.Timezone)
	if os.Getenv("PGSSLMODE") == "" {
		dsn += " sslmode=disable"
	}
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logType),
	})
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
}

func GetDBConnection() *gorm.DB {
	return db
}

func CheckDatabaseHealth() error {
	database, err := db.DB()
	if err != nil {
		return err
	}
	err = database.Ping()
	if err != nil {
		return err
	}
	return nil
}
