package todo

import "errors"

// Task represents the core domain model.
type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var (
	ErrNotFound = errors.New("task not found")
)

// Store defines the interface for data operations.
type Store interface {
	Create(title string) Task
	List() []Task
	Get(id int) (Task, error)
	Delete(id int) error
}
