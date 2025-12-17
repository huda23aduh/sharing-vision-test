package article

import "time"

type Post struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:200;not null;index" json:"title"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Category  string    `gorm:"size:100;not null;index" json:"category"`
	Status    string    `gorm:"size:100;not null;index" json:"status"`
	CreatedAt time.Time `gorm:"column:created_date;index" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_date" json:"updatedAt"`
}
