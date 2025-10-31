package service

import (
	"context"
	"errors"
	"github.com/google/uuid"

	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
)

var (
	ErrNotCourseTeacher  = errors.New("not course teacher")
	ErrScheduleNotFound  = errors.New("schedule not found")
	ErrDuplicateSchedule = errors.New("duplicate schedule")
)

type TeacherScheduleService struct {
	CourseRepo         *repository.CourseRepository
	CourseScheduleRepo *repository.CourseScheduleRepository
	TeacherProfileRepo *repository.TeacherProfileRepository
}

func NewTeacherScheduleService(
	courseRepo *repository.CourseRepository,
	schedRepo *repository.CourseScheduleRepository,
) *TeacherScheduleService {
	return &TeacherScheduleService{
		CourseRepo:         courseRepo,
		CourseScheduleRepo: schedRepo,
	}
}

// 권한: 요청 교사가 해당 코스의 담당인지 확인
func (s *TeacherScheduleService) assertCourseTeacher(ctx context.Context, teacherPID, courseID entity.UUID) error {
	c, err := s.CourseRepo.FindByID(ctx, courseID)
	if err != nil || c == nil {
		return ErrCourseNotFound
	}
	if c.TeacherPersonID != teacherPID {
		return ErrNotCourseTeacher
	}
	return nil
}

// 생성
func (s *TeacherScheduleService) Create(ctx context.Context, teacherPID, courseID entity.UUID, in dto.CreateScheduleRequest) (*repository.ScheduleRow, error) {
	if err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}
	dup, err := s.CourseScheduleRepo.ExistsByKey(ctx, courseID, in.ClassDay, in.StartTime, in.EndTime)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, ErrDuplicateSchedule
	}
	row := map[string]any{
		"id":         toEntityUUID(uuid.New()),
		"course_id":  courseID[:],
		"class_day":  in.ClassDay,
		"start_time": in.StartTime,
		"end_time":   in.EndTime,
	}
	if err := s.CourseScheduleRepo.Create(ctx, row); err != nil {
		return nil, err
	}
	return s.CourseScheduleRepo.FindByKey(ctx, courseID, in.ClassDay, in.StartTime, in.EndTime)
}

// 변경: from 키 → to 키
func (s *TeacherScheduleService) UpdateByKey(ctx context.Context, teacherPID, courseID entity.UUID, from dto.ScheduleKey, to dto.ScheduleKey) (*repository.ScheduleRow, error) {
	if err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return nil, err
	}
	// 기존 존재 확인
	cur, err := s.CourseScheduleRepo.FindByKey(ctx, courseID, from.ClassDay, from.StartTime, from.EndTime)
	if err != nil {
		return nil, err
	}
	if cur == nil {
		return nil, ErrScheduleNotFound
	}
	// 타겟 중복 검사
	if (from.ClassDay != to.ClassDay) || (from.StartTime != to.StartTime) || (from.EndTime != to.EndTime) {
		dup, err := s.CourseScheduleRepo.ExistsByKey(ctx, courseID, to.ClassDay, to.StartTime, to.EndTime)
		if err != nil {
			return nil, err
		}
		if dup {
			return nil, ErrDuplicateSchedule
		}
	}
	fields := map[string]any{
		"class_day":  to.ClassDay,
		"start_time": to.StartTime,
		"end_time":   to.EndTime,
	}
	if err := s.CourseScheduleRepo.UpdateFields(ctx, cur.ID, fields); err != nil {
		return nil, err
	}
	return s.CourseScheduleRepo.FindByID(ctx, cur.ID)
}

// 삭제: 키로
func (s *TeacherScheduleService) DeleteByKey(ctx context.Context, teacherPID, courseID entity.UUID, key dto.ScheduleKey) error {
	if err := s.assertCourseTeacher(ctx, teacherPID, courseID); err != nil {
		return err
	}
	// 존재 확인
	cur, err := s.CourseScheduleRepo.FindByKey(ctx, courseID, key.ClassDay, key.StartTime, key.EndTime)
	if err != nil {
		return err
	}
	if cur == nil {
		return ErrScheduleNotFound
	}
	return s.CourseScheduleRepo.SoftDeleteByKey(ctx, courseID, key.ClassDay, key.StartTime, key.EndTime)
}
