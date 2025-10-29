package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type PeopleHandlers struct {
	Service *service.PeopleService
}

// @Summary      Get my people profile
// @Description  JWT의 person_id로 people 정보를 조회합니다.
// @Tags         People
// @Produce      json
// @Success      200 {object} core.Envelope{data=Repoit_internal_dto.PeopleDataResponse}
// @Failure      401 {object} core.Envelope
// @Failure      404 {object} core.Envelope
// @Router       /people/me [get]
// @Security     Bearer
func (h *PeopleHandlers) GetMyProfile(c *gin.Context) {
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
	p, err := h.Service.GetByID(c, uid)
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
