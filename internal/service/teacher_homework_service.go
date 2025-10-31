package service

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"time"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrHomeworkNotFound = errors.New("homework not found")
)

type TeacherHomeworkService struct {
	Courses *repository.CourseRepository
	Enrolls *repository.EnrollmentRepository
	HWs     *repository.HomeworkRepository
}

func NewTeacherHomeworkService(cr *repository.CourseRepository, er *repository.EnrollmentRepository, hr *repository.HomeworkRepository) *TeacherHomeworkService {
	return &TeacherHomeworkService{Courses: cr, Enrolls: er, HWs: hr}
}

func toE(u uuid.UUID) entity.UUID { var x entity.UUID; copy(x[:], u[:]); return x }

// 담당 교사 권한
func (s *TeacherHomeworkService) assertCourseTeacher(ctx context.Context, teacherPID, courseID entity.UUID) error {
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

// CREATE: 과제 생성 + 현재 수강 학생들에 제출행 생성
func (s *TeacherHomeworkService) Create(ctx context.Context, teacherPID, courseID entity.UUID, req dto.CreateHomeworkRequest) (*repository.HomeworkRow, error) {
	if err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}
	// 날짜 검증
	if _, err := time.Parse("2006-01-02", req.HwDate); err != nil {
		return nil, err
	}

	hwID := toE(uuid.New())
	row := map[string]any{
		"id":                           hwID[:],
		"course_id":                    courseID[:],
		"content":                      req.Content,
		"hw_date":                      req.HwDate,
		"hw_title":                     req.HwTitle,
		"created_by_teacher_person_id": teacherPID[:],
		"created_at":                   time.Now(),
		"updated_at":                   time.Now(),
	}
	if err := s.HWs.Create(ctx, row); err != nil {
		return nil, err
	}

	// 수강 중 학생들 → 제출행 생성
	stuIDs, err := s.Enrolls.ListActiveStudentIDsByCourse(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if err := s.HWs.CreateSubmissions(ctx, hwID, stuIDs); err != nil {
		return nil, err
	}

	return s.HWs.FindByID(ctx, hwID)
}

// UPDATE: 내용/날짜/노트 부분 수정
func (s *TeacherHomeworkService) Update(ctx context.Context, teacherPID, homeworkID entity.UUID, req dto.UpdateHomeworkRequest) (*repository.HomeworkRow, error) {
	got, err := s.HWs.FindByID(ctx, homeworkID)
	if err != nil {
		return nil, err
	}
	if got == nil {
		return nil, ErrHomeworkNotFound
	}
	if err := s.assertCourseTeacher(ctx, teacherPID, got.CourseID); err != nil {
		return nil, err
	}

	fields := map[string]any{}
	if req.Content != nil {
		fields["content"] = *req.Content
	}
	if req.HwDate != nil {
		if _, err := time.Parse("2006-01-02", *req.HwDate); err != nil {
			return nil, err
		}
		fields["hw_date"] = *req.HwDate
	}
	if req.HwTitle != nil {
		fields["note"] = req.HwTitle // nil=변경없음, ""=저장
	}
	if err := s.HWs.UpdateFields(ctx, homeworkID, fields); err != nil {
		return nil, err
	}
	return s.HWs.FindByID(ctx, homeworkID)
}

// 제출 상태 토글 (바디 없이)
// - true 로 바뀌면 submitted_at = now
// - false 로 바뀌면 submitted_at = null
func (s *TeacherHomeworkService) ToggleSubmission(
	ctx context.Context,
	teacherPID, homeworkID, studentID entity.UUID,
) (*dto.HomeworkSubmissionItem, error) {

	// 과제 존재/권한 확인
	hw, err := s.HWs.FindByID(ctx, homeworkID)
	if err != nil {
		return nil, err
	}
	if hw == nil {
		return nil, ErrHomeworkNotFound
	}
	if err := s.assertCourseTeacher(ctx, teacherPID, hw.CourseID); err != nil {
		return nil, err
	}

	// 토글 실행
	newSubmitted, newAt, err := s.HWs.ToggleSubmission(ctx, homeworkID, studentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrHomeworkNotFound // 해당 학생 제출행이 없음
		}
		return nil, err
	}

	var atStr *string
	if newAt != nil {
		s := newAt.UTC().Format(time.RFC3339)
		atStr = &s
	}

	return &dto.HomeworkSubmissionItem{
		StudentID:   studentID.String(),
		Submitted:   newSubmitted,
		SubmittedAt: atStr,
	}, nil
}

// "YYYY-MM" → 달 1일/말일
func monthRangeFromYM(monthYM string) (string, string, error) {
	t, err := time.Parse("2006-01", monthYM)
	if err != nil {
		return "", "", err
	}
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
	last := first.AddDate(0, 1, -1)
	return first.Format("2006-01-02"), last.Format("2006-01-02"), nil
}

// 코스의 한 달치 과제 + 제출상태 조회
func (s *TeacherHomeworkService) ListByMonth(
	ctx context.Context,
	teacherPID, courseID entity.UUID,
	monthYM string, // "YYYY-MM"
) ([]dto.HomeworkWithSubmissions, error) {

	// 담당 교사 권한
	c, err := s.Courses.FindByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, ErrCourseNotFound
	}
	if c.TeacherPersonID != teacherPID {
		return nil, ErrNotCourseTeacher
	}

	start, end, err := monthRangeFromYM(monthYM)
	if err != nil {
		return nil, err
	}

	// 과제들
	hwList, err := s.HWs.ListByCourseAndDateRange(ctx, courseID, start, end)
	if err != nil {
		return nil, err
	}
	if len(hwList) == 0 {
		return []dto.HomeworkWithSubmissions{}, nil
	}

	// 제출 상태 일괄 조회
	hwIDs := make([]entity.UUID, 0, len(hwList))
	for _, hw := range hwList {
		hwIDs = append(hwIDs, hw.ID)
	}
	subMap, err := s.HWs.ListSubmissionsByHomeworkIDs(ctx, hwIDs)
	if err != nil {
		return nil, err
	}

	// 응답 조립
	out := make([]dto.HomeworkWithSubmissions, 0, len(hwList))
	for _, hw := range hwList {
		out = append(out, dto.HomeworkWithSubmissions{
			ID:          hw.ID.String(),
			CourseID:    hw.CourseID.String(),
			HwDate:      hw.HwDate,
			Content:     hw.Content,
			HwTitle:     hw.Hwtitle,
			Submissions: subMap[hw.ID], // 과제별 제출 리스트
		})
	}
	return out, nil
}
