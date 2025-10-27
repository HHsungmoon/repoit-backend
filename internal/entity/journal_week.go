package entity

import "gorm.io/gorm"

type JournalWeek struct {
	ID             UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	StudentID      UUID    `gorm:"column:student_id;type:binary(16);index" json:"studentId"`
	CourseID       UUID    `gorm:"column:course_id;type:binary(16);index"  json:"courseId"`
	WeekEndingDate string  `gorm:"column:week_ending_date;type:date;not null" json:"weekEndingDate"` // 금요일
	Summary        *string `gorm:"column:summary;size:500"                    json:"summary,omitempty"`
	Note           *string `gorm:"column:note;size:500"                       json:"note,omitempty"`
	BaseTime
}

func (j *JournalWeek) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(j) }
func (j *JournalWeek) GetIDPtr() *UUID                { return &j.ID }
func (JournalWeek) TableName() string                 { return "journals_week" }
