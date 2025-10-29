package handler

import (
	"time"

	"Repoit/internal/auth"
	"Repoit/internal/core"
	"Repoit/internal/entity"
	"Repoit/internal/repository"

	"github.com/gin-gonic/gin"
)

// 의존성 주입
type AuthHandlers struct {
	People *repository.PeopleRepository
}

// DTO
type loginPhoneReq struct {
	Phone string `json:"phone" binding:"required"` // 예: "010-1234-5678" or normalized
}
type loginPhoneRes struct {
	AccessToken string `json:"access_token"`
}

type setRoleReq struct {
	Role entity.Role `json:"role" binding:"required,oneof=TEACHER PARENT"`
}

// @Summary      Phone login (dev)
// @Description  people upsert(phone) 후 JWT 발급. 성공 시 access_token만 반환.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body     loginPhoneReq true "phone"
// @Success      200  {object} core.Envelope{data=loginPhoneRes}
// @Failure      400  {object} core.Envelope
// @Router       /public/auth/login/phone [post]
func (h *AuthHandlers) LoginByPhone(c *gin.Context) {
	var req loginPhoneReq
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid request body")
		return
	}

	p, err := h.People.UpsertByPhone(c, req.Phone)
	if err != nil {
		core.InternalServerError(c, "failed to upsert people")
		return
	}

	// 토큰 발급 (개발용 7일)
	role := ""
	if p.Role != "" {
		role = string(p.Role)
	}
	token, err := auth.GenerateAccessToken(p.ID.String(), role, 7*24*time.Hour)
	if err != nil {
		core.InternalServerError(c, "failed to generate token")
		return
	}
	core.OK(c, loginPhoneRes{AccessToken: token})
}

// @Summary      Set role (dev)
// @Description  JWT의 person_id로 role = TEACHER|PARENT 저장. 이후 보호 라우트 접근 가능.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body setRoleReq true "role"
// @Success      200  {object} core.Envelope{data=object{role=string}}
// @Failure      400  {object} core.Envelope
// @Failure      401  {object} core.Envelope
// @Router       /auth/role [post]
// @Security     Bearer
func (h *AuthHandlers) SetRole(c *gin.Context) {
	var req setRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid role")
		return
	}
	pid, ok := core.GetPersonID(c)
	if !ok || pid == "" {
		core.Unauthorized(c, "invalid token")
		return
	}
	// entity.UUID 파싱
	uid, err := entity.FromString(pid)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}
	if err := h.People.UpdateRole(c, uid, req.Role); err != nil {
		core.InternalServerError(c, "failed to update role")
		return
	}
	core.OK(c, gin.H{"role": req.Role})
}
