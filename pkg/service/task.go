package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"taskmanager/pkg/db"
	"time"
)

var ErrNotATeamMember = errors.New("user is not a member of this team")

type TaskService interface {
	CreateTask(ctx context.Context, userID int64, req CreateTaskRequest) (int64, error)
	UpdateTask(ctx context.Context, taskID, userID int64, req UpdateTaskRequest) error
	GetTasks(ctx context.Context, filter db.TaskFilter) ([]db.TaskRow, error)
	GetHistory(ctx context.Context, taskID int64) ([]db.TaskHistoryRow, error)
}

type taskService struct {
	taskRepo db.TaskRepository
	teamRepo db.TeamRepository
	cache    db.Cache
}

func NewTaskService(taskRepo db.TaskRepository, teamRepo db.TeamRepository, cache db.Cache) TaskService {
	return &taskService{taskRepo: taskRepo, teamRepo: teamRepo, cache: cache}
}

func (s *taskService) CreateTask(ctx context.Context, userID int64, req CreateTaskRequest) (int64, error) {
	_, err := s.teamRepo.GetMemberRole(ctx, req.TeamID, userID)
	if err != nil {
		if errors.Is(err, db.ErrTeamNotFound) {
			return 0, ErrNotATeamMember
		}
		return 0, err
	}

	id, err := s.taskRepo.CreateTask(ctx, req.TeamID, userID, req.Title, req.Description)
	if err == nil {
		s.invalidateTeamCache(req.TeamID)
	}

	return id, err
}

func (s *taskService) GetTasks(ctx context.Context, filter db.TaskFilter) ([]db.TaskRow, error) {
	isAllTeamTasks := filter.TeamID != nil && filter.Status == nil && filter.AssigneeID == nil

	var cacheKey string

	if isAllTeamTasks {
		cacheKey = fmt.Sprintf("team:%d:tasks:limit:%d:offset:%d", *filter.TeamID, filter.Limit, filter.Offset)

		cachedData, err := s.cache.Get(ctx, cacheKey)
		if err == nil && cachedData != "" {
			var tasks []db.TaskRow
			if err := json.Unmarshal([]byte(cachedData), &tasks); err == nil {
				return tasks, nil // Успех! Возвращаем из Redis
			}
		}
	}

	tasks, err := s.taskRepo.GetTasks(ctx, filter)
	if err != nil {
		return nil, err
	}

	if isAllTeamTasks && tasks != nil {
		go func(tasksToCache []db.TaskRow) {
			bgCtx := context.Background()
			if data, err := json.Marshal(tasksToCache); err == nil {
				_ = s.cache.Set(bgCtx, cacheKey, string(data), 5*time.Minute)
			}
		}(tasks)
	}

	return tasks, nil
}

func (s *taskService) UpdateTask(ctx context.Context, taskID, userID int64, req UpdateTaskRequest) error {
	teamID, err := s.taskRepo.GetTaskTeamID(ctx, taskID)
	if err != nil {
		return err
	}

	role, err := s.teamRepo.GetMemberRole(ctx, teamID, userID)
	if err != nil || role == "" {
		return errors.New("доступ запрещен: вы не являетесь членом этой команды")
	}

	if req.AssigneeID != nil {
		assigneeRole, err := s.teamRepo.GetMemberRole(ctx, teamID, *req.AssigneeID)
		if err != nil || assigneeRole == "" {
			return errors.New("нельзя назначить задачу на пользователя, не состоящего в этой команде")
		}
	}

	updates := make(map[string]interface{})
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.AssigneeID != nil {
		updates["assignee_id"] = *req.AssigneeID
	}
	if req.Title != nil {
		updates["title"] = *req.Title
	}

	err = s.taskRepo.UpdateTaskWithHistory(ctx, taskID, userID, updates)
	if err == nil {
		s.invalidateTeamCache(teamID)
	}

	return err
}

func (s *taskService) GetHistory(ctx context.Context, taskID int64) ([]db.TaskHistoryRow, error) {
	return s.taskRepo.GetTaskHistory(ctx, taskID)
}

func (s *taskService) invalidateTeamCache(teamID int64) {
	go func() {
		// Используем Background, чтобы отмена HTTP-запроса не прервала очистку
		prefix := fmt.Sprintf("team:%d:tasks:", teamID)
		if s.cache != nil {
			_ = s.cache.DeleteByPrefix(context.Background(), prefix)
		}
	}()
}
