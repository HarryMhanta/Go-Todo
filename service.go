package main

import "errors"

var (
	ErrorTitleRequired = errors.New("title is required")
	ErrorInvalidStatus = errors.New("progress must be one of: todo, in_progress, done")
)

type TodoService struct {
	repo TodoRepository // an interface, so any storage can be plugged in
}

func NewTodoService(repo TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(t Todo) (Todo, error) {
	if t.Title == "" {
		return Todo{}, ErrorTitleRequired
	}
	if t.Progress == "" {
		t.Progress = StatusTodo // default must come BEFORE validation
	}
	if !t.Progress.IsValidStatus() {
		return Todo{}, ErrorInvalidStatus
	}
	return s.repo.Create(t), nil
}

func (s *TodoService) Get(id int) (Todo, error) {
	return s.repo.Get(id)
}

func (s *TodoService) Update(id int, t Todo) (Todo, error) {
	if t.Title == "" {
		return Todo{}, ErrorTitleRequired
	}
	if !t.Progress.IsValidStatus() { // PUT replaces the whole todo, so progress is required
		return Todo{}, ErrorInvalidStatus
	}
	return s.repo.Update(id, t)
}

func (s *TodoService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *TodoService) List() []Todo {
	return s.repo.List()
}
