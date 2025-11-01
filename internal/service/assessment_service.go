package service

import (
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
	"context"
	"time"
)

// service/assessment_service.go
type AssessmentService struct {
	Enrolls  *repository.EnrollmentRepository
	MonthRep *repository.MonthScoreRepository
	Courses  *repository.CourseRepository
}

func (s *AssessmentService) SeedCourseMonthScores(
	ctx context.Context, teacherPID, courseID entity.UUID, monthStart string,
) error {
	crs, err := s.Courses.FindByID(ctx, courseID)
	if err != nil || crs == nil {
		return ErrCourseNotFound
	}
	if crs.TeacherPersonID != teacherPID {
		return ErrNotCourseTeacher
	}

	stuIDs, err := s.Enrolls.ListActiveStudentIDsByCourse(ctx, courseID)
	if err != nil {
		return err
	}
	return s.MonthRep.BulkEnsureForCourseMonth(ctx, courseID, monthStart, stuIDs)
}

func (s *AssessmentService) GetStudentYearScores(
	ctx context.Context, teacherPID, courseID, studentID entity.UUID, year int,
) (*dto.StudentYearScores, error) {
	// 1) 코스 권한 확인
	crs, err := s.Courses.FindByID(ctx, courseID)
	if err != nil || crs == nil {
		return nil, ErrCourseNotFound
	}
	if crs.TeacherPersonID != teacherPID {
		return nil, ErrNotCourseTeacher
	}

	// 2) 해당 연도 월별 점수 조회 (존재하는 월만 리턴됨)
	rows, err := s.MonthRep.ListStudentCourseYear(ctx, studentID, courseID, year)
	if err != nil {
		return nil, err
	}

	// 3) month_start("YYYY-MM-01") → month(1..12) 매핑 테이블
	mmap := map[int]repository.MonthScoreRow{}
	for _, r := range rows {
		t, _ := time.ParseInLocation("2006-01-02", r.MonthStart, time.Local)
		m := int(t.Month())
		mmap[m] = r
	}

	// 4) 1~12월을 모두 채워서 DTO 구성 (없는 달은 nil들)
	out := dto.StudentYearScores{
		StudentID: studentID.String(),
		CourseID:  courseID.String(),
		Year:      year,
		Scores:    make([]dto.MonthScoreItem, 0, 12),
	}
	for m := 1; m <= 12; m++ {
		if r, ok := mmap[m]; ok {
			out.Scores = append(out.Scores, dto.MonthScoreItem{
				Month:      m,
				WeekScore1: r.Week1,
				WeekScore2: r.Week2,
				WeekScore3: r.Week3,
				WeekScore4: r.Week4,
				WeekScore5: r.Week5,
				MonthScore: r.MonthScore,
			})
		} else {
			out.Scores = append(out.Scores, dto.MonthScoreItem{Month: m})
		}
	}
	return &out, nil
}
