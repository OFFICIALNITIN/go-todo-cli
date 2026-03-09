package todo

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) AddTask(title string) error {
	return s.repo.Add(Todo{
		Title:     title,
		Completed: false,
	})
}

func (s *Service) ListTasks() ([]Todo, error) {
	return s.repo.GetAll()
}

func (s *Service) CompleteTask(id int) error {
	return s.repo.MarkDone(id)
}

func (s *Service) DeleteTask(id int) error {
	return s.repo.Delete(id)
}
