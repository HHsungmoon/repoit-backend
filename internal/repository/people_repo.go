package repository

import (
	"context"
	"errors"

	"Repoit/internal/entity"

	"gorm.io/gorm"
)

type PeopleRepository struct{ DB *gorm.DB }

func NewPeopleRepository(db *gorm.DB) *PeopleRepository { return &PeopleRepository{DB: db} }

func (r *PeopleRepository) FindByPhone(ctx context.Context, phone string) (*entity.People, error) {
	var p entity.People
	tx := r.DB.WithContext(ctx).Where("phone = ? AND deleted_at IS NULL", phone).First(&p)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, tx.Error
}

func (r *PeopleRepository) Create(ctx context.Context, phone string) (*entity.People, error) {
	p := &entity.People{
		Phone: phone,
		// Role/Provider/OAuthKey는 선택. 역할은 이후 /auth/role 에서 설정.
	}
	if err := r.DB.WithContext(ctx).Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

// UpsertByPhone: 있으면 반환, 없으면 생성
func (r *PeopleRepository) UpsertByPhone(ctx context.Context, phone string) (*entity.People, error) {
	p, err := r.FindByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if p != nil {
		return p, nil
	}
	return r.Create(ctx, phone)
}

func (r *PeopleRepository) UpdateRole(ctx context.Context, personID entity.UUID, role entity.Role) error {
	return r.DB.WithContext(ctx).Model(&entity.People{}).
		Where("id = ? AND deleted_at IS NULL", personID[:]).
		Update("role", role).Error
}

func (r *PeopleRepository) FindByID(ctx context.Context, id entity.UUID) (*entity.People, error) {
	var p entity.People
	tx := r.DB.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id[:]).
		First(&p)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, tx.Error
}
