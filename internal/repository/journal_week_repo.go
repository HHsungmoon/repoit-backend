package repository

import (
	"context"
	"time"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type JournalWeekRepository struct{ DB *gorm.DB }

func NewJournalWeekRepository(db *gorm.DB) *JournalWeekRepository {
	return &JournalWeekRepository{DB: db}
}

type JournalWeekRow struct {
	ID             entity.UUID
	StudentID      entity.UUID
	CourseID       entity.UUID
	WeekEndingDate string // DATE → "YYYY-MM-DD"로 Select
	Summary        *string
	Note           *string
}

func (r *JournalWeekRepository) FindByUnique(ctx context.Context, studentID, courseID entity.UUID, weekEndingDate string) (*JournalWeekRow, error) {
	var out JournalWeekRow
	tx := r.DB.WithContext(ctx).
		Table("journals_week").
		Select("id, student_id, course_id, DATE_FORMAT(week_ending_date, '%Y-%m-%d') as week_ending_date, summary, note").
		Where("student_id = ? AND course_id = ? AND week_ending_date = ? AND deleted_at IS NULL",
			studentID[:], courseID[:], weekEndingDate).
		Scan(&out)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var z entity.UUID
	if out.ID == z {
		return nil, nil
	}
	return &out, nil
}

func (r *JournalWeekRepository) Create(ctx context.Context, row map[string]any) error {
	return r.DB.WithContext(ctx).Table("journals_week").Create(row).Error
}

func (r *JournalWeekRepository) Now() time.Time { return time.Now() }

func (r *JournalWeekRepository) ListByDateRange(
	ctx context.Context,
	studentID, courseID entity.UUID,
	startDate, endDate string, // "YYYY-MM-DD"
) ([]entity.JournalWeek, error) {

	var rows []entity.JournalWeek
	tx := r.DB.WithContext(ctx).
		Where(`
			student_id = ? AND course_id = ? 
			AND deleted_at IS NULL
			AND week_ending_date BETWEEN ? AND ?`,
			studentID[:], courseID[:], startDate, endDate,
		).
		Order("week_ending_date ASC").
		Find(&rows)

	if tx.Error != nil {
		return nil, tx.Error
	}
	return rows, nil
}
