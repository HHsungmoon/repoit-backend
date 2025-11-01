package service

import (
	"context"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
)

type TeacherCourseService struct {
	Courses   *repository.CourseRepository
	Schedules *repository.CourseScheduleRepository
}

func NewTeacherCourseService(cr *repository.CourseRepository, sr *repository.CourseScheduleRepository) *TeacherCourseService {
	return &TeacherCourseService{Courses: cr, Schedules: sr}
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

// 내 코스 상세조회 (요일/시간 포함)
func (s *TeacherCourseService) GetMyCourseDetail(ctx context.Context, teacherPID, courseID entity.UUID) (*dto.CourseDetail, error) {
	c, err := s.Courses.FindByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrCourseNotFound
	}
	// 담당 교사 본인 여부 확인
	if c.TeacherPersonID != teacherPID {
		return nil, ErrNotCourseTeacher
	}

	// 스케줄 조회
	rows, err := s.Schedules.ListByCourse(ctx, courseID)
	if err != nil {
		return nil, err
	}
	schedules := make([]dto.ScheduleItem, 0, len(rows))
	for _, r := range rows {
		schedules = append(schedules, dto.ScheduleItem{
			ClassDay:  r.ClassDay,
			StartTime: r.StartTime,
			EndTime:   r.EndTime,
		})
	}

	return &dto.CourseDetail{
		ID:        c.ID.String(),
		AcademyID: c.AcademyID.String(),
		Name:      c.Name,
		Schedules: schedules,
	}, nil
}
