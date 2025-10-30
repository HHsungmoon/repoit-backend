package service

import (
	"context"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
)

type TeacherCourseService struct {
	Courses *repository.CourseRepository
}

func NewTeacherCourseService(cr *repository.CourseRepository) *TeacherCourseService {
	return &TeacherCourseService{Courses: cr}
}

func (s *TeacherCourseService) ListMyCourses(ctx context.Context, teacherPID entity.UUID) ([]dto.CourseBrief, error) {
	rows, err := s.Courses.ListByTeacher(ctx, teacherPID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.CourseBrief, 0, len(rows))
	for _, c := range rows {
		out = append(out, dto.CourseBrief{
			ID:        c.ID.String(),
			AcademyID: c.AcademyID.String(),
			Name:      c.Name,
		})
	}
	return out, nil
}
