package service

import (
	"dispatch-server/database/model"

	"gorm.io/gorm"
)

type SiteService struct {
	db *gorm.DB
}

func NewSiteService(db *gorm.DB) *SiteService {
	return &SiteService{db: db}
}

func (s *SiteService) List() ([]model.Site, error) {
	var sites []model.Site
	err := s.db.Order("id asc").Find(&sites).Error
	return sites, err
}

func (s *SiteService) Create(site model.Site) (model.Site, error) {
	err := s.db.Create(&site).Error
	return site, err
}

func (s *SiteService) Update(id uint, site model.Site) (model.Site, error) {
	var existing model.Site
	if err := s.db.First(&existing, id).Error; err != nil {
		return existing, err
	}
	existing = model.Site{
		ID:   id,
		IP:   site.IP,
		Name: site.Name,
	}
	err := s.db.Save(&existing).Error
	return existing, err
}

func (s *SiteService) Delete(id uint) error {
	return s.db.Delete(&model.Site{}, id).Error
}
