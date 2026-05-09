package model

type Issue struct {
	ID       uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	ParentID uint   `gorm:"index;not null" json:"parent_id"`
	Flag     int    `gorm:"default:0" json:"flag"`
	Log      string `gorm:"type:text" json:"log"`
	SiteIP   string `gorm:"type:varchar(45);not null" json:"site_ip"`
}

func (Issue) TableName() string {
	return "issuelist"
}
