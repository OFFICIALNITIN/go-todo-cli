package storage

import (
	"encoding/json"
	"os"

	"gitub.com/OFFICIALNITIN/go-todo-cli/internal/todo"
)

type JSONStore struct {
	FilePath string
}

func (s *JSONStore) GetAll() ([]todo.Todo, error) {
	data, err := os.ReadFile(s.FilePath)
	if err != nil {
		return nil, err
	}

	var todos []todo.Todo
	if len(data) == 0 {
		return todos, nil
	}

	err = json.Unmarshal(data, &todos)
	return todos, err
}

func (s *JSONStore) save(todos []todo.Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.FilePath, data, 0644)
}

func (s *JSONStore) Add(t todo.Todo) error {
	todos, err := s.GetAll()
	if err != nil {
		return err
	}

	t.ID = len(todos) + 1
	todos = append(todos, t)

	return s.save(todos)

}

func (s *JSONStore) Delete(id int) error {
	todos, err := s.GetAll()
	if err != nil {
		return err
	}

	var updated []todo.Todo
	for _, t := range todos {
		if t.ID != id {
			updated = append(updated, t)
		}
	}

	return s.save(updated)
}

func (s *JSONStore) MarkDone(id int) error {
	todos, err := s.GetAll()
	if err != nil {
		return err
	}

	for i := range todos {
		if todos[i].ID == id {
			todos[i].Completed = true
		}
	}

	return s.save(todos)
}
