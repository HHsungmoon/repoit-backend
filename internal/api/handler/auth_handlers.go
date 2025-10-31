package handler

import (
	"time"

	"Repoit/internal/auth"
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/repository"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

// 의존성 주입: Auth 관련 4개 엔드포인트를 한 곳에서 처리
type AuthHandlers struct {
	// Login/Role 업데이트에 사용
	PeopleRepo *repository.PeopleRepository
	// 내 프로필 조회에 사용
	PeopleSvc *service.PeopleService
	// 교사 학원 합류에 사용
	TeacherSvc *service.TeacherService
}

/* ===========================
 *  요청/응답 DTO
 * ===========================*/

type loginPhoneReq struct {
	Phone string `json:"phone" binding:"required"` // 예: "010-1234-5678" or normalized
}
type loginPhoneRes struct {
	AccessToken string `json:"access_token"`
}
type setRoleReq struct {
	Role entity.Role `json:"role" binding:"required,oneof=TEACHER PARENT"`
}

/* ===========================
 *  1) 휴대폰 로그인 (개발용)
 * ===========================*/

// @Summary      휴대폰 로그인 (개발용)
// @Description  People을 phone 기준 upsert하고 JWT(7일, 개발용)를 발급합니다.
// @Tags         01. Auth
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
	p, err := h.PeopleRepo.UpsertByPhone(c, req.Phone)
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

/* ===========================
 *  2) 내 역할 저장 (TEACHER/PARENT)
 * ===========================*/

// @Summary      역할 저장 (개발용)
// @Description  JWT의 person_id로 role = TEACHER|PARENT 저장. 이후 보호 라우트 접근에 사용됩니다.
// @Tags         01. Auth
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
	uid, err := entity.FromString(pid)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}
	if err := h.PeopleRepo.UpdateRole(c, uid, req.Role); err != nil {
		core.InternalServerError(c, "failed to update role")
		return
	}
	core.OK(c, gin.H{"role": req.Role})
}

/* ===========================
 *  3) 내 프로필 조회
 * ===========================*/

// @Summary      내 프로필 조회
// @Description  JWT의 person_id로 People 프로필을 조회합니다.
// @Tags         01. Auth
// @Produce      json
// @Success      200 {object} core.Envelope{data=Repoit_internal_dto.PeopleDataResponse}
// @Failure      401 {object} core.Envelope
// @Failure      404 {object} core.Envelope
// @Router       /people/me [get]
// @Security     Bearer
func (h *AuthHandlers) GetMyProfile(c *gin.Context) {
	pid, ok := core.GetPersonID(c)
	if !ok || pid == "" {
		core.Unauthorized(c, "invalid token")
		return
	}
	uid, err := entity.FromString(pid)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}
	p, err := h.PeopleSvc.GetByID(c, uid)
	if err != nil {
		core.InternalServerError(c, "failed to load profile")
		return
	}
	if p == nil {
		core.NotFound(c, "people not found")
		return
	}
	core.OK(c, dto.FromPeople(p))
}

/* ===========================
 *  4) 학원 코드로 교사 합류
 * ===========================*/

// @Summary     학원 코드로 합류 (교사)
// @Description 6자리 코드로 academy를 조회하고 teacher_profile을 멱등 upsert합니다. JWT의 person_id/role 필요.
// @Tags        01. Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.TeacherJoinByCodeRequest true "join by code"
// @Success     200 {object} core.Envelope{data=dto.TeacherJoinByCodeResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/academies/joinByCode [post]
// @Security    Bearer
func (h *AuthHandlers) JoinByCode(c *gin.Context) {
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	roleStr, _ := core.GetRole(c)
	role := entity.Role(roleStr)

	var req dto.TeacherJoinByCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}
	personID, err := entity.FromString(pidStr)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}

	tp, ac, err := h.TeacherSvc.JoinAcademyByCode(c, personID, role, req.Code, req.Subject)
	if err != nil {
		switch err {
		case service.ErrRoleNotTeacher:
			core.Forbidden(c, "role must be TEACHER")
		case service.ErrAcademyNotFound:
			core.NotFound(c, "academy not found")
		default:
			core.InternalServerError(c, "join failed")
		}
		return
	}

	core.OK(c, dto.TeacherJoinByCodeResponse{
		PersonID:  pidStr,
		Role:      role,
		AcademyID: ac.ID.String(),
		Academy:   ac.Name,
		IsOwner:   tp.IsOwner,
	})
}
