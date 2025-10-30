package service

import (
	"context"
	"errors"
	"time"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
)

var (
	ErrCourseNotFound       = errors.New("course not found")
	ErrCrossAcademyMismatch = errors.New("course and student academy mismatch")
	ErrAlreadyEnrolled      = errors.New("already enrolled")
	ErrNotEnrolled          = errors.New("enrollment not found")
)

type EnrollmentService struct {
	Enrolls  *repository.EnrollmentRepository
	Courses  *repository.CourseRepository
	Students *repository.StudentRepository
	TP       *repository.TeacherProfileRepository
}

func NewEnrollmentService(er *repository.EnrollmentRepository, cr *repository.CourseRepository, sr *repository.StudentRepository, tr *repository.TeacherProfileRepository) *EnrollmentService {
	return &EnrollmentService{Enrolls: er, Courses: cr, Students: sr, TP: tr}
}

// 수강 등록
func (s *EnrollmentService) Enroll(ctx context.Context, ownerPID entity.UUID, courseID entity.UUID, req dto.EnrollStudentRequest) (*entity.Enrollment, error) {
	// 코스 조회
	course, err := s.Courses.FindByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if course == nil {
		return nil, ErrCourseNotFound
	}

	// 오너 검증(코스의 학원 기준)
	isOwner, err := s.TP.IsOwnerOfAcademy(ctx, ownerPID, course.AcademyID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrNotOwner
	}

	// 학생 조회
	stuID, err := entity.FromString(req.StudentID)
	if err != nil {
		return nil, err
	}
	stu, err := s.Students.FindByID(ctx, stuID)
	if err != nil {
		return nil, err
	}
	if stu == nil {
		return nil, ErrStudentNotFound
	}

	// 같은 학원인지 체크
	if stu.AcademyID != course.AcademyID {
		return nil, ErrCrossAcademyMismatch
	}

	// 중복 등록 방지
	exists, err := s.Enrolls.ExistsActive(ctx, courseID, stuID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrAlreadyEnrolled
	}

	// 등록
	en := &entity.Enrollment{
		CourseID:  courseID,
		StudentID: stuID,
		JoinedAt:  time.Now(),
	}
	if err := s.Enrolls.Create(ctx, en); err != nil {
		return nil, err
	}
	return en, nil
}

// 수강 해지(soft)
func (s *EnrollmentService) Unenroll(ctx context.Context, ownerPID entity.UUID, courseID entity.UUID, studentID entity.UUID) error {
	// 코스 조회 + 오너 검증
	course, err := s.Courses.FindByID(ctx, courseID)
	if err != nil {
		return err
	}
	if course == nil {
		return ErrCourseNotFound
	}

	isOwner, err := s.TP.IsOwnerOfAcademy(ctx, ownerPID, course.AcademyID)
	if err != nil {
		return err
	}
	if !isOwner {
		return ErrNotOwner
	}

	// 현재 유효 등록 여부
	exists, err := s.Enrolls.ExistsActive(ctx, courseID, studentID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotEnrolled
	}

	return s.Enrolls.SoftDelete(ctx, courseID, studentID)
}
