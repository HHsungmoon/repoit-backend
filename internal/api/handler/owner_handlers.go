package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type OwnerHandlers struct {
	Svc *service.TeacherService
}

// @Summary     List teachers in academy (owner only)
// @Description 학원 오너가 해당 학원 소속 모든 교사 목록을 조회합니다. academyId 대신 "me"를 넣으면 내 학원으로 조회합니다.
// @Tags        Owners
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Success     200 {object} core.Envelope{data=[]Repoit_internal_dto.TeacherBrief}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Router      /owners/academies/{academyId}/teachers [get]
// @Security    Bearer
func (h *OwnerHandlers) ListAcademyTeachers(c *gin.Context) {
	// JWT에서 person_id
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	pid, err := entity.FromString(pidStr)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}

	aidParam := c.Param("academyId")

	// ✅ "me" 지원: 내(오너) 학원으로 자동 조회 (새 서비스 메서드 없이 레포로 조회)
	if aidParam == "me" {
		aid, ok, err := h.Svc.Teachers.FindOwnerAcademyIDByPerson(c, pid)
		if err != nil {
			core.InternalServerError(c, "failed to resolve my academy")
			return
		}
		if !ok {
			core.Forbidden(c, "owner only")
			return
		}

		list, err := h.Svc.ListTeachersForOwner(c, pid, aid)
		if err != nil {
			switch err {
			case service.ErrNotOwner:
				core.Forbidden(c, "owner only")
			default:
				core.InternalServerError(c, "failed to list teachers")
			}
			return
		}
		core.OK(c, list)
		return
	}

	// 기존: UUID로 직접 조회
	aid, err := entity.FromString(aidParam)
	if err != nil {
		core.BadRequest(c, "invalid academyId")
		return
	}

	list, err := h.Svc.ListTeachersForOwner(c, pid, aid)
	if err != nil {
		switch err {
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		default:
			core.InternalServerError(c, "failed to list teachers")
		}
		return
	}
	core.OK(c, list)
}
