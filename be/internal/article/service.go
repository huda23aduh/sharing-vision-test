package article

type Service interface {
	Create(req PostRequest) error
	GetAll(limit, offset int, status *string) ([]Post, int64, error)
	GetByID(id uint) (*Post, error)
	Update(id uint, req PostRequest) error
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(req PostRequest) error {
	post := Post{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Status:   req.Status,
	}
	return s.repo.Create(&post)
}

func (s *service) GetAll(
	limit, offset int,
	status *string,
) ([]Post, int64, error) {
	return s.repo.FindAll(limit, offset, status)
}

func (s *service) GetByID(id uint) (*Post, error) {
	return s.repo.FindByID(id)
}

func (s *service) Update(id uint, req PostRequest) error {
	post, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	post.Title = req.Title
	post.Content = req.Content
	post.Category = req.Category
	post.Status = req.Status
	return s.repo.Update(post)
}

func (s *service) Delete(id uint) error {
	return s.repo.SoftDelete(id)
}
