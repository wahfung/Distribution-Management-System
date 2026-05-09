package database

import (
	"os"
	"path/filepath"

	"dispatch-server/database/model"

	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(dbPath string, zapLogger *zap.Logger) (*gorm.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&model.Site{}, &model.Task{}, &model.Issue{}); err != nil {
		return nil, err
	}

	zapLogger.Info("database initialized", zap.String("path", dbPath))
	return db, nil
}
