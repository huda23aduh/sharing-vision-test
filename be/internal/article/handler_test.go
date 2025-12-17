package article

type mockService struct{}

func (m *mockService) Create(req PostRequest) error {
	return nil
}
func (m *mockService) GetAll(limit, offset int, status *string) ([]Post, int64, error) {
	return []Post{
		{ID: 1, Title: "Test", Category: "Tech", Status: "publish"},
	}, 1, nil
}
func (m *mockService) GetByID(id uint) (*Post, error) {
	return &Post{ID: id, Title: "Test"}, nil
}
func (m *mockService) Update(id uint, req PostRequest) error {
	return nil
}
func (m *mockService) Delete(id uint) error {
	return nil
}
