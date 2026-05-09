package service

import (
	"dispatch-server/database/model"

	"gorm.io/gorm"
)

type IssueService struct {
	db *gorm.DB
}

func NewIssueService(db *gorm.DB) *IssueService {
	return &IssueService{db: db}
}

type IssueQuery struct {
	ParentID *uint   `form:"parent_id"`
	SiteIP   string  `form:"site_ip"`
}

func (s *IssueService) List(q IssueQuery) ([]model.Issue, error) {
	var issues []model.Issue
	query := s.db.Order("id asc")

	if q.ParentID != nil {
		query = query.Where("parent_id = ?", *q.ParentID)
	}
	if q.SiteIP != "" {
		query = query.Where("site_ip LIKE ?", "%"+q.SiteIP+"%")
	}

	err := query.Find(&issues).Error
	return issues, err
}

func (s *IssueService) UpdateFlag(id uint, flag int) error {
	return s.db.Model(&model.Issue{}).Where("id = ?", id).Update("flag", flag).Error
}

func (s *IssueService) GetLog(id uint) (string, error) {
	var issue model.Issue
	if err := s.db.First(&issue, id).Error; err != nil {
		return "", err
	}
	return issue.Log, nil
}

func (s *IssueService) UpdateResult(id uint, success bool, log string) error {
	flag := 3
	if !success {
		flag = 4
	}
	return s.db.Model(&model.Issue{}).Where("id = ?", id).Updates(map[string]interface{}{
		"flag": flag,
		"log":  log,
	}).Error
}
