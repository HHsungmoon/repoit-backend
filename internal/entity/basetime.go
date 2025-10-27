package entity

import (
	"time"

	"gorm.io/gorm"
)

// 대부분의 마스터 테이블에서 공통 사용 (created_at/updated_at/deleted_at)
type BaseTime struct {
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"         json:"deletedAt,omitempty"`
}
