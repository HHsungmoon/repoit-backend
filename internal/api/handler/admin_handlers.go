// internal/handler/admin_handlers.go
package handler

import (
	"net/http"
	"os"

	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

// 의존성 주입용 핸들러
type AdminHandlers struct {
	Svc *service.AdminService
}

/* =========================
   1) 관리자 부트스트랩 (one-time)
   - Header: X-Admin-Setup-Token == os.Getenv("ADMIN_SETUP_TOKEN")
   - Body:   name, email, phone, password
   ========================= */

// 로컬 요청/응답 타입 (dto 패키지 의존 제거)
type adminBootstrapRequest struct {
	Name     string `json:"name"     binding:"required"`
	Email    string `json:"email"    binding:"required,email"`
	Phone    string `json:"phone"`
	Password string `json:"password" binding:"required,min=8"`
}
type adminResponse struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Email *string `json:"email,omitempty"`
	Phone *string `json:"phone,omitempty"`
}

func toAdminResponse(a *entity.Admin) adminResponse {
	return adminResponse{
		ID:    a.ID.String(),
		Name:  a.Name,
		Email: a.Email,
		Phone: a.Phone,
	}
}

// @Summary      Bootstrap admin (one-time)
// @Description  헤더 X-Admin-Setup-Token 이 일치해야 동작. 관리자 계정 생성 (비번 bcrypt 저장).
// @Tags         2. Admin
// @Accept       json
// @Produce      json
// @Param        X-Admin-Setup-Token header string true "setup token"
// @Param        body body adminBootstrapRequest true "admin"
// @Success      201 {object} core.Envelope{data=adminResponse}
// @Failure      400 {object} core.Envelope
// @Failure      403 {object} core.Envelope
// @Router       /public/admins/bootstrap [post]
func (h *AdminHandlers) BootstrapAdmin(c *gin.Context) {
	token := c.GetHeader("X-Admin-Setup-Token")
	if token == "" || token != os.Getenv("ADMIN_SETUP_TOKEN") {
		core.Forbidden(c, "invalid setup token")
		return
	}
	var req adminBootstrapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}
	admin, err := h.Svc.BootstrapAdmin(c, req.Name, req.Email, req.Phone, req.Password)
	if err != nil {
		core.JSONError(c, http.StatusConflict, "ADMIN_CREATE_FAILED", err.Error())
		return
	}
	core.Created(c, toAdminResponse(admin))
}

/* =========================
   2) 관리자 자격(이메일/패스워드)으로 학원 생성
   - Body: dto.AssignAcademyRequest
   ========================= */

// @Summary      관리자가 학원 추가하기
// @Description  관리자 로그인 없이, 요청 바디에 admin_email/admin_password를 포함해 자격 검증 후 학원을 생성합니다.
// @Tags         2. Admin
// @Accept       json
// @Produce      json
// @Param        body body dto.AssignAcademyRequest true "payload"
// @Success      201 {object} core.Envelope{data=dto.AcademyResponse}
// @Failure      400 {object} core.Envelope
// @Failure      401 {object} core.Envelope
// @Failure      409 {object} core.Envelope
// @Router       /public/admin/academies [post]
func (h *AdminHandlers) CreateAcademyWithAdmin(c *gin.Context) {
	var req dto.AssignAcademyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}
	ac, err := h.Svc.CreateAcademyWithAdminCredential(
		c,
		req.AdminEmail, req.AdminPassword,
		req.Name, req.Code,
		ptrOrEmpty(req.PhoneAcademy),
		ptrOrEmpty(req.PhoneOwner),
		ptrOrEmpty(req.PhoneSubowner),
	)
	if err != nil {
		switch err {
		case service.ErrInvalidAdminCredential:
			core.Unauthorized(c, "invalid admin credential")
		case service.ErrAcademyCodeExists:
			core.Conflict(c, "academy code already exists")
		default:
			core.InternalServerError(c, "failed to create academy")
		}
		return
	}
	core.Created(c, dto.FromAcademy(ac))
}

// 헬퍼: *string → string (nil이면 "")
func ptrOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
