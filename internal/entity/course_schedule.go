package entity

import "gorm.io/gorm"

type CourseSchedule struct {
	ID            UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	CourseID      UUID    `gorm:"column:course_id;type:binary(16);index" json:"courseId"`
	ClassDate     string  `gorm:"column:class_date;type:date;not null"   json:"classDate"`
	StartTime     string  `gorm:"column:start_time;type:time;not null"   json:"startTime"`
	EndTime       string  `gorm:"column:end_time;type:time;not null"     json:"endTime"`
	HomeworkTitle *string `gorm:"column:homework_title;size:100"         json:"homeworkTitle,omitempty"`
	IsCanceled    bool    `gorm:"column:is_canceled;not null;default:false" json:"isCanceled"`
	BaseTime
}

func (cs *CourseSchedule) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(cs) }
func (cs *CourseSchedule) GetIDPtr() *UUID                { return &cs.ID }
func (CourseSchedule) TableName() string                  { return "course_schedules" }
