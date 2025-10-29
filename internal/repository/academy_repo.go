package repository

import (
	"context"
	"errors"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type AcademyRepository struct{ DB *gorm.DB }

func NewAcademyRepository(db *gorm.DB) *AcademyRepository { return &AcademyRepository{DB: db} }

func (r *AcademyRepository) Create(ctx context.Context, a *entity.Academy) error {
	return r.DB.WithContext(ctx).Create(a).Error
}

func (r *AcademyRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var n int64
	if err := r.DB.WithContext(ctx).Model(&entity.Academy{}).
		Where("code = ? AND deleted_at IS NULL", code).
		Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *AcademyRepository) FindByCode(ctx context.Context, code string) (*entity.Academy, error) {
	var a entity.Academy
	tx := r.DB.WithContext(ctx).Where("code = ? AND deleted_at IS NULL", code).First(&a)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &a, tx.Error
}
