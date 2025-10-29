package service

import (
	"Repoit/internal/entity"
	"Repoit/internal/repository"
	"context"
	"gorm.io/gorm"
)

type PeopleService struct {
	DB     *gorm.DB
	People *repository.PeopleRepository
}

func NewPeopleService(db *gorm.DB, people *repository.PeopleRepository) *PeopleService {
	return &PeopleService{DB: db, People: people}
}

func (s *PeopleService) GetByID(ctx context.Context, id entity.UUID) (*entity.People, error) {
	return s.People.FindByID(ctx, id)
}
