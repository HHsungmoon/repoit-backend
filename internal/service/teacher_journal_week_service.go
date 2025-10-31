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
	ErrStudentNotEnrolled = errors.New("student not enrolled in course")
	ErrWeekNotFriday      = errors.New("week_ending_date must be Friday")
	ErrJournalWeekExists  = errors.New("journal_week already exists for this student & course & week")
)

type TeacherJournalWeekService struct {
	Courses     *repository.CourseRepository
	Enrollments *repository.EnrollmentRepository
	JWs         *repository.JournalWeekRepository
}

func NewTeacherJournalWeekService(cr *repository.CourseRepository, er *repository.EnrollmentRepository, jr *repository.JournalWeekRepository) *TeacherJournalWeekService {
	return &TeacherJournalWeekService{Courses: cr, Enrollments: er, JWs: jr}
}

// 담당 교사 권한 검사
func (s *TeacherJournalWeekService) assertCourseTeacher(ctx context.Context, teacherPID, courseID entity.UUID) error {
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

func isFriday(ymd string) (bool, error) {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return false, err
	}
	// Monday=1 ... Sunday=0(Go는 Sunday=0)
	return t.Weekday() == time.Friday, nil
}

// 학생 주간일지 생성
func (s *TeacherJournalWeekService) Create(
	ctx context.Context,
	teacherPID, courseID, studentID entity.UUID,
	req dto.CreateWeekJournalRequest,
) (*dto.JournalWeekResponse, error) {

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

	// 금요일 검증(스키마 비고상 애플리케이션 보장 권장 → 실제 검증 추가)
	if okFri, err := isFriday(req.WeekEndingDate); err != nil {
		return nil, err
	} else if !okFri {
		return nil, ErrWeekNotFriday
	}

	// 중복 방지
	exist, err := s.JWs.FindByUnique(ctx, studentID, courseID, req.WeekEndingDate)
	if err != nil {
		return nil, err
	}
	if exist != nil {
		return nil, ErrJournalWeekExists
	}

	// 생성
	jid := toE(uuid.New())
	row := map[string]any{
		"id":               jid[:],
		"student_id":       studentID[:],
		"course_id":        courseID[:],
		"week_ending_date": req.WeekEndingDate,
		"summary":          req.Summary,
		"note":             req.Note,
		"created_at":       s.JWs.Now(),
		"updated_at":       s.JWs.Now(),
	}
	if err := s.JWs.Create(ctx, row); err != nil {
		return nil, err
	}

	return &dto.JournalWeekResponse{
		ID:             jid.String(),
		StudentID:      studentID.String(),
		CourseID:       courseID.String(),
		WeekEndingDate: req.WeekEndingDate,
		Summary:        req.Summary,
		Note:           req.Note,
	}, nil
}

func monthRange(monthStart string) (string, string, error) {
	t, err := time.Parse("2006-01-02", monthStart)
	if err != nil {
		return "", "", err
	}
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
	// 다음달 1일 - 1일 = 말일
	nextMonth := first.AddDate(0, 1, 0)
	last := nextMonth.AddDate(0, 0, -1)
	return first.Format("2006-01-02"), last.Format("2006-01-02"), nil
}

// 월 단위 조회: 해당 달의 주간일지(금요일 기준 4~5건 예상) 리스트
func (s *TeacherJournalWeekService) ListByMonth(
	ctx context.Context,
	teacherPID, courseID, studentID entity.UUID,
	monthStart string, // "YYYY-MM-01"
) ([]dto.JournalWeekResponse, error) {

	// 권한/수강 여부 검증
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

	start, end, err := monthRange(monthStart)
	if err != nil {
		return nil, err
	}

	rows, err := s.JWs.ListByDateRange(ctx, studentID, courseID, start, end)
	if err != nil {
		return nil, err
	}

	out := make([]dto.JournalWeekResponse, 0, len(rows))
	for _, jm := range rows {
		out = append(out, dto.JournalWeekResponse{
			ID:             jm.ID.String(),
			StudentID:      jm.StudentID.String(),
			CourseID:       jm.CourseID.String(),
			WeekEndingDate: jm.WeekEndingDate, // "YYYY-MM-DD" (금요일)
			Summary:        jm.Summary,
			Note:           jm.Note,
		})
	}
	return out, nil // 결과가 0개여도 200 OK + 빈 리스트
}
