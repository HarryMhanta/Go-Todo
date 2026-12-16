package repository

import (
	"api/model"
	"errors"
	"sync"
)

var ErrorNotFound = errors.New("todo not found")

type Store struct {
	mu     sync.Mutex
	todos  map[int]model.Todo
	nextID int
}

func NewStore() *Store {
	return &Store{
		todos:  make(map[int]model.Todo),
		nextID: 1,
	}
}

func (s *Store) Create(t model.Todo) model.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.nextID
	s.nextID++
	s.todos[t.ID] = t
	return t
}

func (s *Store) Get(id int) (model.Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.todos[id]
	if !ok {
		return model.Todo{}, ErrorNotFound
	}
	return t, nil
}

func (s *Store) Update(id int, t model.Todo) (model.Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.todos[id]
	if !ok {
		return model.Todo{}, ErrorNotFound
	}
	t.ID = id
	s.todos[id] = t
	return t, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.todos[id]
	if !ok {
		return ErrorNotFound
	}
	delete(s.todos, id)
	return nil
}

func (s *Store) List() []model.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	todos := make([]model.Todo, 0, len(s.todos))
	for _, t := range s.todos {
		todos = append(todos, t)
	}
	return todos
}
