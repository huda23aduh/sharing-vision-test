package article

import "gorm.io/gorm"

type Repository interface {
	Create(post *Post) error
	FindAll(limit, offset int, status *string) ([]Post, int64, error)
	FindByID(id uint) (*Post, error)
	Update(post *Post) error
	Delete(id uint) error
	SoftDelete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(post *Post) error {
	return r.db.Create(post).Error
}

func (r *repository) FindAll(
	limit, offset int,
	status *string,
) ([]Post, int64, error) {

	var posts []Post
	var total int64

	// ✅ ALWAYS set model first
	query := r.db.Model(&Post{})

	// Exclude thrash by default
	if status != nil {
		query = query.Where("status = ?", *status)
	} else {
		query = query.Where("status != ?", "thrash")
	}

	// Count BEFORE pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	err := query.
		Order("created_date DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).
		Error

	return posts, total, err
}

func (r *repository) FindByID(id uint) (*Post, error) {
	var post Post
	err := r.db.First(&post, id).Error
	return &post, err
}

func (r *repository) Update(post *Post) error {
	return r.db.Save(post).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&Post{}, id).Error
}

func (r *repository) SoftDelete(id uint) error {
	return r.db.Model(&Post{}).
		Where("id = ?", id).
		Update("status", "thrash").
		Error
}
