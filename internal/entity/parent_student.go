package entity

import (
	"time"

	"gorm.io/gorm"
)

type ParentStudent struct {
	PersonID  UUID           `gorm:"column:person_id;type:binary(16);primaryKey" json:"personId"`
	StudentID UUID           `gorm:"column:student_id;type:binary(16);primaryKey" json:"studentId"`
	LinkedAt  time.Time      `gorm:"column:linked_at;not null;autoCreateTime"    json:"linkedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"                     json:"deletedAt,omitempty"`
}

func (ParentStudent) TableName() string { return "parent_students" }
