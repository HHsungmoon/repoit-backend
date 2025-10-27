package entity

import "gorm.io/gorm"

type Student struct {
	ID        UUID    `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	AcademyID UUID    `gorm:"column:academy_id;type:binary(16);index" json:"academyId"`
	Name      string  `gorm:"column:name;size:50;not null"          json:"name"`
	Birth     *string `gorm:"column:birth;type:date"                json:"birth,omitempty"`
	Code      string  `gorm:"column:code;type:char(6);not null;uniqueIndex" json:"code"`
	TeacherID UUID    `gorm:"column:teacher_id;type:binary(16);index" json:"teacherId"`
	BaseTime
}

func (s *Student) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(s) }
func (s *Student) GetIDPtr() *UUID                { return &s.ID }
func (Student) TableName() string                 { return "students" }
