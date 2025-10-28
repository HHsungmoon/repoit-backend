package api

import (
	"Repoit/internal/repository"

	"gorm.io/gorm"
)

func wireAuthHandlers(db *gorm.DB) *AuthHandlers {
	return &AuthHandlers{
		People: repository.NewPeopleRepository(db),
	}
}

func wirePeopleHandlers(db *gorm.DB) *PeopleHandlers {
	return &PeopleHandlers{
		People: repository.NewPeopleRepository(db),
	}
}
