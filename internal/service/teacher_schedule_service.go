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
	ErrNotCourseTeacher = errors.New("not course teacher")
	ErrScheduleNotFound = errors.New("schedule not found")
	ErrEndBeforeStart   = errors.New("end before start")
)

type TeacherScheduleService struct {
	Courses   *repository.CourseRepository
	Schedules *repository.CourseScheduleRepository
}

func NewTeacherScheduleService(cr *repository.CourseRepository, sr *repository.CourseScheduleRepository) *TeacherScheduleService {
	return &TeacherScheduleService{Courses: cr, Schedules: sr}
}

func toUUID(u uuid.UUID) entity.UUID { var x entity.UUID; copy(x[:], u[:]); return x }

// 교사 권한: 요청자(personID)가 해당 코스의 teacher_person_id인가?
func (s *TeacherScheduleService) assertCourseTeacher(ctx context.Context, teacherPID, courseID entity.UUID) (*entity.Course, error) {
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
	return c, nil
}

// 시간 문자열 표준화: "HH:MM" -> "HH:MM:00"
func normTimeHHMMtoHHMMSS(t string) (string, error) {
	// 매우 간단한 정규화: 길이 5면 :00 붙임, 8이면 그대로
	switch len(t) {
	case 5:
		return t + ":00", nil
	case 8:
		return t, nil
	default:
		// 최소 검증: 파싱 시도
		if _, err := time.Parse("15:04", t); err == nil {
			return t + ":00", nil
		}
		if _, err := time.Parse("15:04:05", t); err == nil {
			return t, nil
		}
		return "", errors.New("invalid time format")
	}
}

// 날짜 유효성
func parseYMD(s string) (time.Time, error) { return time.Parse("2006-01-02", s) }

// ----------------- 1) 반복 일정 생성 -----------------
func (s *TeacherScheduleService) CreateRepeat(ctx context.Context, teacherPID, courseID entity.UUID, req dto.CreateRepeatSchedulesRequest) (*dto.CreateRepeatSchedulesResponse, error) {
	// 권한
	if _, err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}

	start, err := parseYMD(req.StartDate)
	if err != nil {
		return nil, err
	}
	end, err := parseYMD(req.EndDate)
	if err != nil {
		return nil, err
	}
	if end.Before(start) {
		return nil, ErrEndBeforeStart
	}

	st, err := normTimeHHMMtoHHMMSS(req.StartTime)
	if err != nil {
		return nil, err
	}
	et, err := normTimeHHMMtoHHMMSS(req.EndTime)
	if err != nil {
		return nil, err
	}

	// 요일 세트(1=Mon..7=Sun)
	weekdaySet := map[int]struct{}{}
	for _, w := range req.Weekdays {
		if w < 1 || w > 7 {
			return nil, errors.New("weekday out of range")
		}
		weekdaySet[w] = struct{}{}
	}

	created := 0
	skipped := 0
	var dates []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		// Go: Monday=1 ... Sunday=0 -> 변환: Sun=7
		wd := int(d.Weekday()) // Sun=0
		if wd == 0 {
			wd = 7
		}
		if _, ok := weekdaySet[wd]; !ok {
			continue
		}

		ymd := d.Format("2006-01-02")

		ex, err := s.Schedules.ExistsByCourseAndDate(ctx, courseID, ymd)
		if err != nil {
			return nil, err
		}
		if ex {
			skipped++
			continue
		}

		newID := toUUID(uuid.New())
		row := map[string]any{
			"id":             newID[:], // BINARY(16)
			"course_id":      courseID[:],
			"class_date":     ymd,
			"start_time":     st,
			"end_time":       et,
			"homework_title": nil,   // 반복생성은 null
			"canceled":       false, // 기본 false
			"created_at":     time.Now(),
			"updated_at":     time.Now(),
		}
		if err := s.Schedules.Create(ctx, row); err != nil {
			return nil, err
		}
		created++
		dates = append(dates, ymd)
	}

	return &dto.CreateRepeatSchedulesResponse{
		Created: created,
		Skipped: skipped,
		Dates:   dates,
	}, nil
}

// ----------------- 2) 단일 일정 생성 -----------------
func (s *TeacherScheduleService) CreateSingle(ctx context.Context, teacherPID, courseID entity.UUID, req dto.CreateScheduleRequest) (*repository.ScheduleRow, error) {
	// 권한
	if _, err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}

	if _, err := parseYMD(req.ClassDate); err != nil {
		return nil, err
	}
	st, err := normTimeHHMMtoHHMMSS(req.StartTime)
	if err != nil {
		return nil, err
	}
	et, err := normTimeHHMMtoHHMMSS(req.EndTime)
	if err != nil {
		return nil, err
	}

	// 중복 체크
	ex, err := s.Schedules.ExistsByCourseAndDate(ctx, courseID, req.ClassDate)
	if err != nil {
		return nil, err
	}
	if ex {
		return nil, errors.New("schedule exists on that date")
	}

	newID := toUUID(uuid.New())
	row := map[string]any{
		"id":             newID,
		"course_id":      courseID[:],
		"class_date":     req.ClassDate,
		"start_time":     st,
		"end_time":       et,
		"homework_title": req.HomeworkTitle, // nil 허용
		"canceled":       false,
		"created_at":     time.Now(),
		"updated_at":     time.Now(),
	}
	if err := s.Schedules.Create(ctx, row); err != nil {
		return nil, err
	}

	// 조회해서 반환
	retID := toUUID(uuid.Must(uuid.FromBytes(row["id"].([]byte))))
	return s.Schedules.FindByID(ctx, retID)
}

// ----------------- 3) 단일 일정 수정 -----------------
func (s *TeacherScheduleService) UpdateSingle(ctx context.Context, teacherPID, scheduleID entity.UUID, req dto.UpdateScheduleRequest) (*repository.ScheduleRow, error) {
	// 스케줄 로드
	got, err := s.Schedules.FindByID(ctx, scheduleID)
	if err != nil {
		return nil, err
	}
	if got == nil {
		return nil, ErrScheduleNotFound
	}

	// 권한(해당 코스의 담당 교사)
	if _, err := s.assertCourseTeacher(ctx, teacherPID, got.CourseID); err != nil {
		return nil, err
	}

	fields := map[string]any{}
	if req.ClassDate != nil {
		if _, err := parseYMD(*req.ClassDate); err != nil {
			return nil, err
		}
		fields["class_date"] = *req.ClassDate
	}
	if req.StartTime != nil {
		st, err := normTimeHHMMtoHHMMSS(*req.StartTime)
		if err != nil {
			return nil, err
		}
		fields["start_time"] = st
	}
	if req.EndTime != nil {
		et, err := normTimeHHMMtoHHMMSS(*req.EndTime)
		if err != nil {
			return nil, err
		}
		fields["end_time"] = et
	}
	if req.HomeworkTitle != nil {
		// 빈 문자열을 넣으면 "", nil을 넣으면 NULL
		fields["homework_title"] = req.HomeworkTitle
	}
	if req.Canceled != nil {
		fields["canceled"] = *req.Canceled
	}
	if len(fields) == 0 {
		return got, nil // 변경 없음
	}
	fields["updated_at"] = time.Now()

	if err := s.Schedules.UpdateFields(ctx, scheduleID, fields); err != nil {
		return nil, err
	}
	return s.Schedules.FindByID(ctx, scheduleID)
}
