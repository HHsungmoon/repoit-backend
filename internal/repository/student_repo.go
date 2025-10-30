package repository

import (
	"context"
	"time"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type StudentRepository struct{ DB *gorm.DB }

func NewStudentRepository(db *gorm.DB) *StudentRepository { return &StudentRepository{DB: db} }

// academy 내 code 중복 여부
func (r *StudentRepository) ExistsCodeInAcademy(ctx context.Context, academyID entity.UUID, code string, excludeID *entity.UUID) (bool, error) {
	q := r.DB.WithContext(ctx).Table("students").
		Where("academy_id = ? AND code = ? AND deleted_at IS NULL", academyID[:], code)
	if excludeID != nil {
		q = q.Where("id <> ?", excludeID[:])
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

// 생성
func (r *StudentRepository) Create(ctx context.Context, s *entity.Student) error {
	return r.DB.WithContext(ctx).Create(s).Error
}

// 단건 조회(academy 스코프)
func (r *StudentRepository) FindByIDInAcademy(ctx context.Context, academyID, studentID entity.UUID) (*entity.Student, error) {
	var s entity.Student
	err := r.DB.WithContext(ctx).
		Where("id = ? AND academy_id = ? AND deleted_at IS NULL", studentID[:], academyID[:]).
		First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &s, err
}

// 리스트(academy 전체, 소프트삭제 제외)
func (r *StudentRepository) ListByAcademy(ctx context.Context, academyID entity.UUID) ([]entity.Student, error) {
	var out []entity.Student
	err := r.DB.WithContext(ctx).
		Where("academy_id = ? AND deleted_at IS NULL", academyID[:]).
		Order("name ASC").
		Find(&out).Error
	return out, err
}

// 부분 업데이트(필드 맵 기반)
func (r *StudentRepository) UpdateFields(ctx context.Context, studentID entity.UUID, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.DB.WithContext(ctx).
		Table("students").
		Where("id = ? AND deleted_at IS NULL", studentID[:]).
		Updates(fields).Error
}

// 소프트 삭제
func (r *StudentRepository) SoftDelete(ctx context.Context, studentID entity.UUID) error {
	return r.DB.WithContext(ctx).
		Table("students").
		Where("id = ? AND deleted_at IS NULL", studentID[:]).
		Update("deleted_at", time.Now()).Error
}

func (r *StudentRepository) FindByID(ctx context.Context, id entity.UUID) (*entity.Student, error) {
	var s entity.Student
	err := r.DB.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id[:]).
		First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &s, err
}
