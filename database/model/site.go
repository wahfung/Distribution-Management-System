package model

type Site struct {
	ID   uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	IP   string `gorm:"type:varchar(45);uniqueIndex;not null" json:"ip"`
	Name string `gorm:"type:varchar(100);not null" json:"name"`
}

func (Site) TableName() string {
	return "sitelist"
}
