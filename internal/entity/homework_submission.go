package entity

import (
	"time"

	"gorm.io/gorm"
)

// 학생별 과제 제출 여부 (복합 PK)
type HomeworkSubmission struct {
	HomeworkID  UUID            `gorm:"column:homework_id;type:binary(16);primaryKey" json:"homeworkId"`
	StudentID   UUID            `gorm:"column:student_id;type:binary(16);primaryKey"  json:"studentId"`
	Submitted   bool            `gorm:"column:submitted;not null;default:false"       json:"submitted"`
	SubmittedAt *time.Time      `gorm:"column:submitted_at"                            json:"submittedAt,omitempty"`
	DeletedAt   gorm.DeletedAt  `gorm:"column:deleted_at;index"                        json:"deletedAt,omitempty"`
}

func (HomeworkSubmission) TableName() string { return "homework_submissions" }
