package repository

import (
	"context"
	"time"

	"Repoit/internal/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MonthScoreRepository struct{ DB *gorm.DB }

func NewMonthScoreRepository(db *gorm.DB) *MonthScoreRepository { return &MonthScoreRepository{DB: db} }

func (r *MonthScoreRepository) BulkEnsureForCourseMonth(
	ctx context.Context, courseID entity.UUID, monthStart string, studentIDs []entity.UUID,
) error {
	if len(studentIDs) == 0 {
		return nil
	}

	rows := make([]map[string]any, 0, len(studentIDs))
	for _, sid := range studentIDs {
		u := uuid.New()
		var id entity.UUID
		copy(id[:], u[:]) // entity.UUID([16]byte) 로 복사

		rows = append(rows, map[string]any{
			"id":          id[:],
			"student_id":  sid[:],
			"course_id":   courseID[:],
			"month_start": monthStart, // "YYYY-MM-01"
			// weekscore_1~5, monthscore => NULL 기본
		})
	}
	return r.DB.WithContext(ctx).
		Table("month_scores").
		Clauses(clause.OnConflict{DoNothing: true}). // UNIQUE 충돌 시 무시(멱등)
		Create(&rows).Error
}

type MonthScoreRow struct {
	StudentID  entity.UUID `gorm:"column:student_id"`
	CourseID   entity.UUID `gorm:"column:course_id"`
	MonthStart string      `gorm:"column:month_start"` // "YYYY-MM-01"
	Week1      *int        `gorm:"column:weekscore_1"`
	Week2      *int        `gorm:"column:weekscore_2"`
	Week3      *int        `gorm:"column:weekscore_3"`
	Week4      *int        `gorm:"column:weekscore_4"`
	Week5      *int        `gorm:"column:weekscore_5"`
	MonthScore *int        `gorm:"column:monthscore"`
}

// 학생/코스의 해당 연도 월점수 전부 조회 (존재하는 월만 반환)
func (r *MonthScoreRepository) ListStudentCourseYear(
	ctx context.Context, studentID, courseID entity.UUID, year int,
) ([]MonthScoreRow, error) {
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")    // YYYY-01-01
	end := time.Date(year, 12, 31, 23, 59, 59, 0, time.Local).Format("2006-01-02") // YYYY-12-31 (date 비교면 >= and <=도 OK)

	var rows []MonthScoreRow
	tx := r.DB.WithContext(ctx).
		Table("month_scores").
		Select("student_id, course_id, month_start, weekscore_1, weekscore_2, weekscore_3, weekscore_4, weekscore_5, monthscore").
		Where("student_id = ? AND course_id = ? AND month_start BETWEEN ? AND ? AND deleted_at IS NULL",
			studentID[:], courseID[:], start, end).
		Order("month_start ASC").
		Scan(&rows)
	return rows, tx.Error
}
