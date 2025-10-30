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

// 코스 단건 조회
func (r *CourseRepository) FindByID(ctx context.Context, id entity.UUID) (*entity.Course, error) {
	var c entity.Course
	err := r.DB.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id[:]).
		First(&c).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &c, err
}

func (r *CourseRepository) ListByTeacher(ctx context.Context, teacherPID entity.UUID) ([]entity.Course, error) {
	var rows []entity.Course
	err := r.DB.WithContext(ctx).
		Where("teacher_person_id = ? AND deleted_at IS NULL", teacherPID[:]).
		Order("created_at DESC").
		Find(&rows).Error
	return rows, err
}
