package database

import (
	"dispatch-server/database/model"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB, logger *zap.Logger) {
	var siteCount int64
	db.Model(&model.Site{}).Count(&siteCount)
	if siteCount > 0 {
		logger.Info("seed skipped, data already exists")
		return
	}

	sites := []model.Site{
		{IP: "192.168.1.101", Name: "生产服务器A"},
		{IP: "192.168.1.102", Name: "生产服务器B"},
		{IP: "192.168.1.103", Name: "测试服务器C"},
	}
	db.Create(&sites)

	now := time.Now()
	tasks := []model.Task{
		{Version: "1.0.0", Flag: 1, CreateTime: now.Add(-24 * time.Hour)},
		{Version: "1.0.1", Flag: 0, CreateTime: now},
	}
	db.Create(&tasks)

	issues := []model.Issue{
		{ParentID: 1, Flag: 3, Log: "升级成功", SiteIP: "192.168.1.101"},
		{ParentID: 1, Flag: 3, Log: "升级成功", SiteIP: "192.168.1.102"},
		{ParentID: 1, Flag: 3, Log: "升级成功", SiteIP: "192.168.1.103"},
		{ParentID: 2, Flag: 0, Log: "", SiteIP: "192.168.1.101"},
		{ParentID: 2, Flag: 0, Log: "", SiteIP: "192.168.1.102"},
		{ParentID: 2, Flag: 0, Log: "", SiteIP: "192.168.1.103"},
	}
	db.Create(&issues)

	logger.Info("seed data inserted")
}
