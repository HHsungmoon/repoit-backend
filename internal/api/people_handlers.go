package api

import (
	"Repoit/internal/core"
	"Repoit/internal/entity"
	"Repoit/internal/repository"

	"github.com/gin-gonic/gin"
)

type PeopleHandlers struct {
	People *repository.PeopleRepository
}

type PeopleMeRes struct {
	ID       string           `json:"id"`
	Role     entity.Role      `json:"role"`
	Name     *string          `json:"name,omitempty"`
	Phone    string           `json:"phone"`
	Provider *entity.Provider `json:"provider,omitempty"`
	OAuthKey *string          `json:"oauthKey,omitempty"`
}

// @Summary      Get my people profile
// @Description  JWT의 person_id로 people 정보를 조회합니다.
// @Tags         People
// @Produce      json
// @Success      200 {object} core.Envelope{data=internal_api.PeopleMeRes}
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
		core.Unauthorized(c, "invalid person_id")
		return
	}
	p, err := h.People.FindByID(c, uid)
	if err != nil {
		core.InternalServerError(c, "failed to load profile")
		return
	}
	if p == nil {
		core.NotFound(c, "people not found")
		return
	}
	res := PeopleMeRes{
		ID:       p.ID.String(),
		Role:     p.Role,
		Name:     p.Name,
		Phone:    p.Phone,
		Provider: p.Provider,
		OAuthKey: p.OAuthKey,
	}
	core.OK(c, res)
}
