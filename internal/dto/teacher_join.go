package dto

import "Repoit/internal/entity"

type TeacherJoinByCodeRequest struct {
	Code    string  `json:"code" binding:"required,len=6"` // 학원 6자리 코드
	Subject *string `json:"subject,omitempty"`             // 선택
}

type TeacherJoinByCodeResponse struct {
	PersonID  string      `json:"person_id"`
	Role      entity.Role `json:"role"`
	AcademyID string      `json:"academy_id"`
	Academy   string      `json:"academy_name"`
	IsOwner   bool        `json:"is_owner"`
}
