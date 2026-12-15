package main

import (
	"errors"
	"sync"
)

var ErrorNotFound = errors.New("todo not found")

type Store struct {
	mu     sync.Mutex
	todos  map[int]Todo
	nextID int
}

func NewStore() *Store {
	return &Store{
		todos:  make(map[int]Todo),
		nextID: 1,
	}
}

type TodoRepository interface {
	Create(t Todo) Todo
	Get(id int) (Todo, error)
	Update(id int, t Todo) (Todo, error)
	Delete(id int) error
	List() []Todo
}

func (s *Store) Create(t Todo) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.nextID
	s.nextID++
	s.todos[t.ID] = t
	return t
}

func (s *Store) Get(id int) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.todos[id]
	if !ok {
		return Todo{}, ErrorNotFound
	}
	return t, nil
}

func (s *Store) Update(id int, t Todo) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.todos[id]
	if !ok {
		return Todo{}, ErrorNotFound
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

func (s *Store) List() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	todos := make([]Todo, 0, len(s.todos))
	for _, t := range s.todos {
		todos = append(todos, t)
	}
	return todos
}

// Todo Store::Create(t Todo) Todo {
// 	s.mu.Lock()
// 	defer s.mu.Unlock()
// 	t.ID = s.nextID
// 	s.nextID++
// 	s.todos[t.ID] = t
// 	return t
// }
