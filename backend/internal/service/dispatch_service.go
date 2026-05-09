package service

import (
	"fmt"
	"time"

	"dispatch-server/database/model"
	ws "dispatch-server/backend/internal/websocket"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DispatchService struct {
	db       *gorm.DB
	hub      *ws.Hub
	interval time.Duration
	logger   *zap.Logger
}

func NewDispatchService(db *gorm.DB, hub *ws.Hub, intervalSec int, logger *zap.Logger) *DispatchService {
	return &DispatchService{
		db:       db,
		hub:      hub,
		interval: time.Duration(intervalSec) * time.Second,
		logger:   logger,
	}
}

func (s *DispatchService) Start() {
	go s.resultLoop()
	go s.dispatchLoop()
}

func (s *DispatchService) dispatchLoop() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for range ticker.C {
		s.dispatch()
	}
}

func (s *DispatchService) dispatch() {
	var tasks []model.Task
	if err := s.db.Where("flag = 0").Find(&tasks).Error; err != nil {
		s.logger.Error("query pending tasks failed", zap.Error(err))
		return
	}

	for _, task := range tasks {
		var issues []model.Issue
		if err := s.db.Where("parent_id = ? AND flag = 1", task.ID).Find(&issues).Error; err != nil {
			s.logger.Error("query pending issues failed", zap.Error(err), zap.Uint("task_id", task.ID))
			continue
		}

		for _, issue := range issues {
			if !s.hub.IsOnline(issue.SiteIP) {
				continue
			}

			msg := ws.DispatchMessage{
				Type:        ws.TypeDispatch,
				TaskID:      task.ID,
				IssueID:     issue.ID,
				Version:     task.Version,
				DownloadURL: fmt.Sprintf("/static/uploads/%s/", task.Version),
			}

			if s.hub.SendToIP(issue.SiteIP, msg) {
				s.db.Model(&model.Issue{}).Where("id = ?", issue.ID).Update("flag", 2)
				s.logger.Info("dispatched to client",
					zap.Uint("issue_id", issue.ID),
					zap.String("site_ip", issue.SiteIP),
					zap.String("version", task.Version),
				)
			}
		}

		s.checkTaskCompletion(task.ID)
	}
}

func (s *DispatchService) resultLoop() {
	for result := range s.hub.Results {
		flag := 3
		if !result.Success {
			flag = 4
		}

		s.db.Model(&model.Issue{}).Where("id = ?", result.IssueID).Updates(map[string]interface{}{
			"flag": flag,
			"log":  result.Log,
		})

		s.logger.Info("received result",
			zap.Uint("issue_id", result.IssueID),
			zap.Bool("success", result.Success),
		)

		var issue model.Issue
		if err := s.db.First(&issue, result.IssueID).Error; err == nil {
			s.checkTaskCompletion(issue.ParentID)
		}
	}
}

func (s *DispatchService) checkTaskCompletion(taskID uint) {
	var pendingCount int64
	s.db.Model(&model.Issue{}).Where("parent_id = ? AND flag < 3", taskID).Count(&pendingCount)
	if pendingCount == 0 {
		s.db.Model(&model.Task{}).Where("id = ?", taskID).Update("flag", 1)
		s.logger.Info("task completed", zap.Uint("task_id", taskID))
	}
}
