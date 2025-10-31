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

// 같은 날짜 중복 여부 (course_id + class_date)
func (r *CourseScheduleRepository) ExistsByCourseAndDate(ctx context.Context, courseID entity.UUID, classDate string) (bool, error) {
	var n int64
	err := r.DB.WithContext(ctx).
		Table("course_schedules").
		Where("course_id = ? AND class_date = ? AND deleted_at IS NULL", courseID[:], classDate).
		Count(&n).Error
	return n > 0, err
}

// 단일 생성
func (r *CourseScheduleRepository) Create(ctx context.Context, row map[string]any) error {
	return r.DB.WithContext(ctx).Table("course_schedules").Create(row).Error
}

// 벌크 생성(성공한 것만 들어감)
func (r *CourseScheduleRepository) CreateMany(ctx context.Context, rows []map[string]any) error {
	if len(rows) == 0 {
		return nil
	}
	return r.DB.WithContext(ctx).Table("course_schedules").Create(&rows).Error
}

// ID로 조회(스코프 확인용으로 course_id도 함께 리턴)
type ScheduleRow struct {
	ID            entity.UUID
	CourseID      entity.UUID
	ClassDate     string
	StartTime     string
	EndTime       string
	HomeworkTitle *string
	Canceled      bool
}

func (r *CourseScheduleRepository) FindByID(ctx context.Context, id entity.UUID) (*ScheduleRow, error) {
	var out ScheduleRow
	tx := r.DB.WithContext(ctx).
		Table("course_schedules").
		Select("id, course_id, class_date, start_time, end_time, homework_title, IFNULL(canceled, 0) as canceled").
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

// 부분 수정
func (r *CourseScheduleRepository) UpdateFields(ctx context.Context, id entity.UUID, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return r.DB.WithContext(ctx).
		Table("course_schedules").
		Where("id = ? AND deleted_at IS NULL", id[:]).
		Updates(fields).Error
}

// (선택) 논리삭제가 필요하면 추가
func (r *CourseScheduleRepository) SoftDelete(ctx context.Context, id entity.UUID) error {
	return r.DB.WithContext(ctx).
		Table("course_schedules").
		Where("id = ? AND deleted_at IS NULL", id[:]).
		Update("deleted_at", time.Now()).Error
}

type CourseScheduleRow struct {
	ID       entity.UUID
	CourseID entity.UUID
}
