package repository

import (
	"api/model"
)

type TodoRepository interface {
	Create(t model.Todo) model.Todo
	Get(id int) (model.Todo, error)
	Update(id int, t model.Todo) (model.Todo, error)
	Delete(id int) error
	List() []model.Todo
}