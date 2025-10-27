package entity

import (
	"time"

	"gorm.io/gorm"
)

// 복합 PK + 소프트 삭제
type Enrollment struct {
	CourseID  UUID            `gorm:"column:course_id;type:binary(16);primaryKey" json:"courseId"`
	StudentID UUID            `gorm:"column:student_id;type:binary(16);primaryKey" json:"studentId"`
	JoinedAt  time.Time       `gorm:"column:joined_at;not null;autoCreateTime"    json:"joinedAt"`
	DeletedAt gorm.DeletedAt  `gorm:"column:deleted_at;index"                     json:"deletedAt,omitempty"`
}

func (Enrollment) TableName() string { return "enrollments" }
