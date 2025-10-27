package entity

import "gorm.io/gorm"

type Course struct {
	ID              UUID   `gorm:"column:id;type:binary(16);primaryKey" json:"id"`
	AcademyID       UUID   `gorm:"column:academy_id;type:binary(16);index" json:"academyId"`
	TeacherPersonID UUID   `gorm:"column:teacher_person_id;type:binary(16);index"  json:"teacherPersonId"`
	Name            string `gorm:"column:name;size:60;not null"           json:"name"`
	BaseTime
}

func (c *Course) BeforeCreate(tx *gorm.DB) error { return SetIDIfZero(c) }
func (c *Course) GetIDPtr() *UUID                { return &c.ID }
func (Course) TableName() string                 { return "courses" }
