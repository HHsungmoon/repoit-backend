package entity

import "gorm.io/gorm"

type MonthScore struct {
	ID         UUID   `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	StudentID  UUID   `gorm:"column:student_id;type:binary(16);index" json:"studentId"`
	CourseID   UUID   `gorm:"column:course_id;type:binary(16);index"  json:"courseId"`
	MonthStart string `gorm:"column:month_start;type:date;not null"   json:"monthStart"` // YYYY-MM-01

	WeekScore1 *uint16 `gorm:"column:weekscore_1" json:"weekScore1,omitempty"`
	WeekScore2 *uint16 `gorm:"column:weekscore_2" json:"weekScore2,omitempty"`
	WeekScore3 *uint16 `gorm:"column:weekscore_3" json:"weekScore3,omitempty"`
	WeekScore4 *uint16 `gorm:"column:weekscore_4" json:"weekScore4,omitempty"`
	WeekScore5 *uint16 `gorm:"column:weekscore_5" json:"weekScore5,omitempty"`
	MonthScore *uint16 `gorm:"column:monthscore"  json:"monthScore,omitempty"`

	BaseTime // created_at, updated_at, deleted_at
}

func (m *MonthScore) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(m) }
func (m *MonthScore) GetIDPtr() *UUID                { return &m.ID }
func (MonthScore) TableName() string                 { return "month_scores" }
