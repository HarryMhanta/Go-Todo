package model

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInprogress Status = "in_progress"
	StatusDone       Status = "done"
)

type Todo struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Progress Status `json:"progress"`
}

func (s Status) IsValidStatus() bool {
	switch s {
	case StatusTodo, StatusInprogress, StatusDone:
		return true
	}
	return false
}
