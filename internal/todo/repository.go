package todo

type Repository interface {
	GetAll() ([]Todo, error)
	Add(todo Todo) error
	Delete(id int) error
	MarkDone(id int) error
}
