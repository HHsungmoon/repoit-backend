package service

import (
	"context"
	"errors"
	"time"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrJournalMonthExists   = errors.New("journal_month already exists for this student & course & month")
	ErrJournalMonthNotFound = errors.New("journal_month not found for this student & course & month")
)

type TeacherJournalMonthService struct {
	Courses     *repository.CourseRepository
	Enrollments *repository.EnrollmentRepository
	JMs         *repository.JournalMonthRepository
}

func NewTeacherJournalMonthService(
	cr *repository.CourseRepository,
	er *repository.EnrollmentRepository,
	jmr *repository.JournalMonthRepository,
) *TeacherJournalMonthService {
	return &TeacherJournalMonthService{Courses: cr, Enrollments: er, JMs: jmr}
}

// 담당 교사 권한
func (s *TeacherJournalMonthService) assertCourseTeacher(ctx context.Context, teacherPID, courseID entity.UUID) error {
	c, err := s.Courses.FindByID(ctx, courseID)
	if err != nil {
		return err
	}
	if c == nil {
		return ErrCourseNotFound
	}
	if c.TeacherPersonID != teacherPID {
		return ErrNotCourseTeacher
	}
	return nil
}

// "YYYY-MM" -> "YYYY-MM-01"
func monthStartFromYM(monthYM string) (string, error) {
	t, err := time.Parse("2006-01", monthYM)
	if err != nil {
		return "", err
	}
	// normalize to first day
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02"), nil
}

// 생성
func (s *TeacherJournalMonthService) Create(ctx context.Context, teacherPID, courseID, studentID entity.UUID, req *dto.CreateMonthJournalRequest) (*dto.JournalMonthResponse, error) {
	// 권한
	if err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}
	// 수강 여부
	ok, err := s.Enrollments.ExistsActive(ctx, courseID, studentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrStudentNotEnrolled
	}
	// month_start 계산
	ms, err := monthStartFromYM(req.MonthStart)
	if err != nil {
		return nil, err
	}
	// 중복 방지
	exist, err := s.JMs.FindByUnique(ctx, studentID, courseID, ms)
	if err != nil {
		return nil, err
	}
	if exist != nil {
		return nil, ErrJournalMonthExists
	}
	// 생성
	jid := toE(uuid.New())
	row := map[string]any{
		"id":          jid[:],
		"student_id":  studentID[:],
		"course_id":   courseID[:],
		"month_start": ms,
		"summary":     req.Summary,
		"note":        req.Note,
		"created_at":  s.JMs.Now(),
		"updated_at":  s.JMs.Now(),
	}
	if err := s.JMs.Create(ctx, row); err != nil {
		return nil, err
	}
	return &dto.JournalMonthResponse{
		ID:         jid.String(),
		StudentID:  studentID.String(),
		CourseID:   courseID.String(),
		MonthStart: req.MonthStart,
		Summary:    req.Summary,
		Note:       req.Note,
	}, nil
}

// 조회
func (s *TeacherJournalMonthService) Get(ctx context.Context, teacherPID, courseID, studentID entity.UUID, MonthStart string) (*dto.JournalMonthResponse, error) {
	// 권한 + 수강여부
	if err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}
	ok, err := s.Enrollments.ExistsActive(ctx, courseID, studentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrStudentNotEnrolled
	}
	// 조회
	ms, err := monthStartFromYM(MonthStart)
	if err != nil {
		return nil, err
	}
	jm, err := s.JMs.FindByUnique(ctx, studentID, courseID, ms)
	if err != nil {
		return nil, err
	}
	if jm == nil {
		return nil, ErrJournalMonthNotFound
	}
	// 응답
	return &dto.JournalMonthResponse{
		ID:         jm.ID.String(),
		StudentID:  jm.StudentID.String(),
		CourseID:   jm.CourseID.String(),
		MonthStart: MonthStart,
		Summary:    jm.Summary,
		Note:       jm.Note,
	}, nil
}
