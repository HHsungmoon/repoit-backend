package repository

import (
	"context"
	"time"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type CourseScheduleRepository struct{ DB *gorm.DB }

func NewCourseScheduleRepository(db *gorm.DB) *CourseScheduleRepository {
	return &CourseScheduleRepository{DB: db}
}

// 키 중복 검사: (course_id, class_day, start_time, end_time)
func (r *CourseScheduleRepository) ExistsByKey(ctx context.Context, courseID entity.UUID, day uint8, start, end string) (bool, error) {
	var n int64
	err := r.DB.WithContext(ctx).
		Table("course_schedules").
		Where("course_id = ? AND class_day = ? AND start_time = ? AND end_time = ? AND deleted_at IS NULL",
			courseID[:], day, start, end).
		Count(&n).Error
	return n > 0, err
}

// 생성
func (r *CourseScheduleRepository) Create(ctx context.Context, row map[string]any) error {
	return r.DB.WithContext(ctx).Table("course_schedules").Create(row).Error
}

// 단건 조회(id)
type ScheduleRow struct {
	ID        entity.UUID
	CourseID  entity.UUID
	ClassDay  uint8
	StartTime string
	EndTime   string
}

func (r *CourseScheduleRepository) FindByID(ctx context.Context, id entity.UUID) (*ScheduleRow, error) {
	var out ScheduleRow
	tx := r.DB.WithContext(ctx).
		Table("course_schedules").
		Select("id, course_id, class_day, start_time, end_time").
		Where("id = ? AND deleted_at IS NULL", id[:]).
		Limit(1).
		Scan(&out)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var zero entity.UUID
	if out.ID == zero {
		return nil, nil
	}
	return &out, nil
}

// 키로 조회
func (r *CourseScheduleRepository) FindByKey(ctx context.Context, courseID entity.UUID, day uint8, start, end string) (*ScheduleRow, error) {
	var out ScheduleRow
	tx := r.DB.WithContext(ctx).
		Table("course_schedules").
		Select("id, course_id, class_day, start_time, end_time").
		Where("course_id = ? AND class_day = ? AND start_time = ? AND end_time = ? AND deleted_at IS NULL",
			courseID[:], day, start, end).
		Limit(1).
		Scan(&out)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var zero entity.UUID
	if out.ID == zero {
		return nil, nil
	}
	return &out, nil
}

// 부분 수정(id 기준)
func (r *CourseScheduleRepository) UpdateFields(ctx context.Context, id entity.UUID, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.DB.WithContext(ctx).
		Table("course_schedules").
		Where("id = ? AND deleted_at IS NULL", id[:]).
		Updates(fields).Error
}

// 삭제(soft)
func (r *CourseScheduleRepository) SoftDeleteByKey(ctx context.Context, courseID entity.UUID, day uint8, start, end string) error {
	return r.DB.WithContext(ctx).
		Table("course_schedules").
		Where("course_id = ? AND class_day = ? AND start_time = ? AND end_time = ? AND deleted_at IS NULL",
			courseID[:], day, start, end).
		Update("deleted_at", time.Now()).
		Error
}

// ListByCourse: 코스의 (삭제되지 않은) 모든 수업시간 반환
func (r *CourseScheduleRepository) ListByCourse(ctx context.Context, courseID entity.UUID) ([]ScheduleRow, error) {
	var rows []ScheduleRow
	tx := r.DB.WithContext(ctx).
		Table("course_schedules").
		Select("id, course_id, class_day, start_time, end_time").
		Where("course_id = ? AND deleted_at IS NULL", courseID[:]).
		Order("class_day ASC, start_time ASC").
		Scan(&rows)
	return rows, tx.Error
}
