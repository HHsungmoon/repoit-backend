package service

import (
	"context"
	"errors"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrTeacherNotInAcademy = errors.New("teacher not in academy")
)

type CourseService struct {
	DB       *gorm.DB
	Courses  *repository.CourseRepository
	Teachers *repository.TeacherProfileRepository
}

func NewCourseService(db *gorm.DB, cr *repository.CourseRepository, tr *repository.TeacherProfileRepository) *CourseService {
	return &CourseService{DB: db, Courses: cr, Teachers: tr}
}

// 오너 검증 + 교사 소속 검증 후 코스 생성
func (s *CourseService) CreateCourseAsOwner(
	ctx context.Context,
	ownerPID entity.UUID,
	academyID entity.UUID,
	req dto.CreateCourseRequest,
) (*entity.Course, error) {

	isOwner, err := s.Teachers.IsOwnerOfAcademy(ctx, ownerPID, academyID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrNotOwner
	}

	teacherPID, err := entity.FromString(req.TeacherPersonID)
	if err != nil {
		return nil, err
	}

	inAcademy, err := s.Teachers.ExistsInAcademy(ctx, teacherPID, academyID)
	if err != nil {
		return nil, err
	}
	if !inAcademy {
		return nil, ErrTeacherNotInAcademy
	}

	c := &entity.Course{
		ID:              toEntityUUID(uuid.New()),
		AcademyID:       academyID,
		TeacherPersonID: teacherPID,
		Name:            req.Name,
	}

	if err := s.Courses.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}
