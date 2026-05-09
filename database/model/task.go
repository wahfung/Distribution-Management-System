package model

import "time"

type Task struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Version    string    `gorm:"type:varchar(50);not null" json:"version"`
	Flag       int       `gorm:"default:0" json:"flag"`
	CreateTime time.Time `gorm:"autoCreateTime" json:"create_time"`
}

func (Task) TableName() string {
	return "tasklist"
}
