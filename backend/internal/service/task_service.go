package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"dispatch-server/database/model"

	"gorm.io/gorm"
)

type TaskService struct {
	db        *gorm.DB
	uploadDir string
}

func NewTaskService(db *gorm.DB, uploadDir string) *TaskService {
	return &TaskService{db: db, uploadDir: uploadDir}
}

func (s *TaskService) List() ([]model.Task, error) {
	var tasks []model.Task
	err := s.db.Order("id desc").Find(&tasks).Error
	return tasks, err
}

type UpdateFileEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type UpdateJSON struct {
	Version string            `json:"version"`
	Files   []UpdateFileEntry `json:"files"`
}

func (s *TaskService) Create(version string, appFile, sqlFile *multipart.FileHeader) (model.Task, error) {
	var task model.Task

	var pendingCount int64
	s.db.Model(&model.Task{}).Where("flag = 0").Count(&pendingCount)
	if pendingCount > 0 {
		return task, errors.New("存在未完成的任务，请先完成后再创建新任务")
	}

	if appFile == nil && sqlFile == nil {
		return task, errors.New("请至少上传应用包或SQL文件之一")
	}

	versionDir := filepath.Join(s.uploadDir, version)
	if err := os.MkdirAll(versionDir, 0755); err != nil {
		return task, fmt.Errorf("创建版本目录失败: %w", err)
	}

	updateInfo := UpdateJSON{Version: version, Files: []UpdateFileEntry{}}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if appFile != nil {
			if err := saveFile(appFile, versionDir); err != nil {
				return fmt.Errorf("保存应用包失败: %w", err)
			}
			updateInfo.Files = append(updateInfo.Files, UpdateFileEntry{Path: appFile.Filename, Type: "app"})
		}

		if sqlFile != nil {
			if err := saveFile(sqlFile, versionDir); err != nil {
				return fmt.Errorf("保存SQL文件失败: %w", err)
			}
			updateInfo.Files = append(updateInfo.Files, UpdateFileEntry{Path: sqlFile.Filename, Type: "sql"})
		}

		jsonData, err := json.MarshalIndent(updateInfo, "", "  ")
		if err != nil {
			return fmt.Errorf("生成update.json失败: %w", err)
		}
		if err := os.WriteFile(filepath.Join(versionDir, "update.json"), jsonData, 0644); err != nil {
			return fmt.Errorf("写入update.json失败: %w", err)
		}

		task = model.Task{Version: version, Flag: 0}
		if err := tx.Create(&task).Error; err != nil {
			return err
		}

		var sites []model.Site
		if err := tx.Find(&sites).Error; err != nil {
			return err
		}

		for _, site := range sites {
			issue := model.Issue{
				ParentID: task.ID,
				Flag:     0,
				SiteIP:   site.IP,
			}
			if err := tx.Create(&issue).Error; err != nil {
				return err
			}
		}

		return nil
	})

	return task, err
}

func (s *TaskService) UpdateFlag(id uint, flag int) error {
	return s.db.Model(&model.Task{}).Where("id = ?", id).Update("flag", flag).Error
}

func (s *TaskService) Delete(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("parent_id = ?", id).Delete(&model.Issue{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Task{}, id).Error
	})
}

func saveFile(fh *multipart.FileHeader, dir string) error {
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(filepath.Join(dir, fh.Filename))
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}
