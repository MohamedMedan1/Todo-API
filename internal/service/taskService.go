package service

import (
	"TodoAPI/internal/model"
	"TodoAPI/internal/repository"
	"context"
)

type TaskService struct{
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
    return &TaskService{repo}
}

func (s *TaskService) GetTasks(ctx context.Context) ([]model.Task,error) {
	return s.repo.GetTasks(ctx);
}

func (s *TaskService) GetTaskById(ctx context.Context,id int64) (model.Task,error) {
	return s.repo.GetTaskById(ctx,id);
}

func (s *TaskService) CreateTask(ctx context.Context,title string) (model.Task,error) {
	return s.repo.CreateTask(ctx,title);
}

func (s *TaskService) UpdateTask(ctx context.Context,id int64,title *string,completed *bool) (error) {
	return s.repo.UpdateTask(ctx,id,title,completed);
}

func (s *TaskService) DeleteTask(ctx context.Context,id int64) (error) {
	return s.repo.DeleteTask(ctx,id);
}
