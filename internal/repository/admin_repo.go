package repository

import (
	"context"
	"errors"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type AdminRepository struct{ DB *gorm.DB }

func NewAdminRepository(db *gorm.DB) *AdminRepository { return &AdminRepository{DB: db} }

func (r *AdminRepository) Create(ctx context.Context, a *entity.Admin) error {
	return r.DB.WithContext(ctx).Create(a).Error
}

func (r *AdminRepository) FindByEmail(ctx context.Context, email string) (*entity.Admin, error) {
	var a entity.Admin
	tx := r.DB.WithContext(ctx).
		Where("email = ? AND deleted_at IS NULL", email).
		First(&a)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) { // ← 여기!
		return nil, nil
	}
	return &a, tx.Error
}
