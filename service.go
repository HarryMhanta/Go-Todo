package main

import (
	"errors"
	"api/repository"
	"api/model"
)

var (
	ErrorTitleRequired = errors.New("title is required")
	ErrorInvalidStatus = errors.New("progress must be one of: todo, in_progress, done")
)

type TodoService struct {
	repo repository.TodoRepository // an interface, so any storage can be plugged in
}

func NewTodoService(repo repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(t model.Todo) (model.Todo, error) {
	if t.Title == "" {
		return model.Todo{}, ErrorTitleRequired
	}
	if t.Progress == "" {
		t.Progress = model.StatusTodo // default must come BEFORE validation
	}
	if !t.Progress.IsValidStatus() {
		return model.Todo{}, ErrorInvalidStatus
	}
	return s.repo.Create(t), nil
}

func (s *TodoService) Get(id int) (model.Todo, error) {
	return s.repo.Get(id)
}

func (s *TodoService) Update(id int, t model.Todo) (model.Todo, error) {
	if t.Title == "" {
		return model.Todo{}, ErrorTitleRequired
	}
	if !t.Progress.IsValidStatus() { // PUT replaces the whole todo, so progress is required
		return model.Todo{}, ErrorInvalidStatus
	}
	return s.repo.Update(id, t)
}

func (s *TodoService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *TodoService) List() []model.Todo {
	return s.repo.List()
}
