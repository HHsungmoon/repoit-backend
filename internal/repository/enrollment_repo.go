package repository

import (
	"context"
	"time"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type EnrollmentRepository struct{ DB *gorm.DB }

func NewEnrollmentRepository(db *gorm.DB) *EnrollmentRepository { return &EnrollmentRepository{DB: db} }

// 현재 유효한(soft-deleted 아님) 수강 여부
func (r *EnrollmentRepository) ExistsActive(ctx context.Context, courseID, studentID entity.UUID) (bool, error) {
	var n int64
	err := r.DB.WithContext(ctx).
		Table("enrollments").
		Where("course_id = ? AND student_id = ? AND deleted_at IS NULL", courseID[:], studentID[:]).
		Count(&n).Error
	return n > 0, err
}

// 생성(등록)
func (r *EnrollmentRepository) Create(ctx context.Context, e *entity.Enrollment) error {
	return r.DB.WithContext(ctx).Create(e).Error
}

// 해지(soft delete)
func (r *EnrollmentRepository) SoftDelete(ctx context.Context, courseID, studentID entity.UUID) error {
	tx := r.DB.WithContext(ctx).
		Table("enrollments").
		Where("course_id = ? AND student_id = ? AND deleted_at IS NULL", courseID[:], studentID[:]).
		Update("deleted_at", time.Now())
	return tx.Error
}

func (r *EnrollmentRepository) ListActiveStudentIDsByCourse(ctx context.Context, courseID entity.UUID) ([]entity.UUID, error) {
	var rows []struct{ StudentID []byte }
	err := r.DB.WithContext(ctx).
		Table("enrollments").
		Select("student_id").
		Where("course_id = ? AND deleted_at IS NULL", courseID[:]).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]entity.UUID, 0, len(rows))
	for _, v := range rows {
		var id entity.UUID
		copy(id[:], v.StudentID)
		out = append(out, id)
	}
	return out, nil
}
