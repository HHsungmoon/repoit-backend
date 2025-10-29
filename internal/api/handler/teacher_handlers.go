package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherHandlers struct {
	Svc *service.TeacherService
}

// @Summary     Join academy by 6-digit code (teacher)
// @Description 코드로 academy 조회 후 teacher_profile을 멱등 upsert. JWT의 person_id/role 필요.
// @Tags        Teacher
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
func (h *TeacherHandlers) JoinByCode(c *gin.Context) {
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

	tp, ac, err := h.Svc.JoinAcademyByCode(c, personID, role, req.Code, req.Subject)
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
