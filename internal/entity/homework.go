package entity

import "gorm.io/gorm"

type Homework struct {
	ID       UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	CourseID UUID    `gorm:"column:course_id;type:binary(16);index" json:"courseId"`
	HwDate   string  `gorm:"column:hw_date;type:date;not null"      json:"hwDate"`
	Content  string  `gorm:"column:content;size:200;not null"        json:"content"`
	Hwtitle  *string `gorm:"column:note;size:200"                   json:"note,omitempty"`
	BaseTime
}

func (h *Homework) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(h) }
func (h *Homework) GetIDPtr() *UUID                { return &h.ID }
func (Homework) TableName() string                 { return "homeworks" }
