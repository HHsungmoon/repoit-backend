package entity

import "gorm.io/gorm"

type JournalMonth struct {
	ID         UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	StudentID  UUID    `gorm:"column:student_id;type:binary(16);index" json:"studentId"`
	CourseID   UUID    `gorm:"column:course_id;type:binary(16);index"  json:"courseId"`
	MonthStart string  `gorm:"column:month_start;type:date;not null"   json:"monthStart"` // YYYY-MM-01
	Summary    *string `gorm:"column:summary;size:1000"                json:"summary,omitempty"`
	Note       *string `gorm:"column:note;size:1000"                   json:"note,omitempty"`
	BaseTime
}

func (j *JournalMonth) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(j) }
func (j *JournalMonth) GetIDPtr() *UUID                { return &j.ID }
func (JournalMonth) TableName() string                 { return "journals_month" }
