package repository

import (
	"context"
	"time"

	"Repoit/internal/entity"
	"gorm.io/gorm"
)

type JournalMonthRepository struct{ DB *gorm.DB }

func NewJournalMonthRepository(db *gorm.DB) *JournalMonthRepository {
	return &JournalMonthRepository{DB: db}
}

// 유니크키로 존재여부 조회: (student_id, course_id, month_start)
func (r *JournalMonthRepository) FindByUnique(ctx context.Context, studentID, courseID entity.UUID, monthStart string) (*entity.JournalMonth, error) {
	var out entity.JournalMonth
	tx := r.DB.WithContext(ctx).
		Where("student_id = ? AND course_id = ? AND month_start = ? AND deleted_at IS NULL",
			studentID[:], courseID[:], monthStart).
		Limit(1).
		Find(&out)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var z entity.UUID
	if out.ID == z {
		return nil, nil
	}
	return &out, nil
}

func (r *JournalMonthRepository) Create(ctx context.Context, row map[string]any) error {
	return r.DB.WithContext(ctx).Table("journals_month").Create(row).Error
}

func (r *JournalMonthRepository) Now() time.Time { return time.Now() }
