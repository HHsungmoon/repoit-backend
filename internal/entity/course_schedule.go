package entity

import "gorm.io/gorm"

type CourseSchedule struct {
	ID        UUID   `gorm:"column:id;type:binary(16);primaryKey"        json:"id"`
	CourseID  UUID   `gorm:"column:course_id;type:binary(16);index"       json:"courseId"`
	ClassDay  uint8  `gorm:"column:class_day;type:tinyint unsigned;not null" json:"classDay"`
	StartTime string `gorm:"column:start_time;type:time;not null"        json:"startTime"`
	EndTime   string `gorm:"column:end_time;type:time;not null"          json:"endTime"`
	BaseTime
}

func (m *CourseSchedule) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(m) }
func (m *CourseSchedule) GetIDPtr() *UUID                { return &m.ID }
func (CourseSchedule) TableName() string                 { return "course_schedules" }
