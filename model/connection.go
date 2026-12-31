package model

import (
	"github.com/glebarez/sqlite"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(viper.GetString("database")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}
	// db = db.Debug()
	db.AutoMigrate(&Subscription{}, &Post{}, &Media{}, &Message{}, &MessageMedia{})

	// Downloads finish in parallel. SQLite makes writers compete for the file and
	// fails one that keeps losing, so make them take turns on one connection.
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)

	return db, nil
}
