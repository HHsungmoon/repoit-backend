package repository

import (
	"context"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type CourseRepository struct{ DB *gorm.DB }

func NewCourseRepository(db *gorm.DB) *CourseRepository { return &CourseRepository{DB: db} }

func (r *CourseRepository) Create(ctx context.Context, c *entity.Course) error {
	return r.DB.WithContext(ctx).Create(c).Error
}
