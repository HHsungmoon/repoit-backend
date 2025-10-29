// internal/dto/AssignAcademyRequest.go
package dto

import "Repoit/internal/entity"

// 관리자의 자격(이메일/비밀번호)로 학원을 생성/할당할 때 쓰는 입력 DTO
type AssignAcademyRequest struct {
	AdminEmail    string  `json:"admin_email"    binding:"required,email"`
	AdminPassword string  `json:"admin_password" binding:"required"`
	Name          string  `json:"name"           binding:"required"`
	Code          string  `json:"code"           binding:"required,len=6"` // 숫자 6자리
	PhoneAcademy  *string `json:"phone_academy,omitempty"`
	PhoneOwner    *string `json:"phone_owner,omitempty"`
	PhoneSubowner *string `json:"phone_subowner,omitempty"`
}

type AcademyResponse struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Code             string  `json:"code"`
	CreatedByAdminID *string `json:"created_by_admin_id,omitempty"`
	PhoneAcademy     *string `json:"phone_academy,omitempty"`
	PhoneOwner       *string `json:"phone_owner,omitempty"`
	PhoneSubOwner    *string `json:"phone_subOwner,omitempty"` // entity의 json:"phoneSubOwner"와 구분 가능하도록 유지
}

// 엔티티 → DTO 변환 헬퍼
func FromAcademy(a *entity.Academy) AcademyResponse {
	var createdByAdminID *string
	if a.CreatedByAdminID != nil {
		s := a.CreatedByAdminID.String()
		createdByAdminID = &s
	}
	return AcademyResponse{
		ID:               a.ID.String(),
		Name:             a.Name,
		Code:             a.Code,
		CreatedByAdminID: createdByAdminID,
		PhoneAcademy:     a.PhoneAcademy,
		PhoneOwner:       a.PhoneOwner,
		PhoneSubOwner:    a.PhoneSubOwner,
	}
}
