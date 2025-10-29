package dto

import "Repoit/internal/entity"

type PeopleDataResponse struct {
	ID       string           `json:"id"`
	Role     entity.Role      `json:"role"`
	Name     *string          `json:"name,omitempty"`
	Phone    string           `json:"phone"`
	Provider *entity.Provider `json:"provider,omitempty"`
	OAuthKey *string          `json:"oauthKey,omitempty"`
}

func FromPeople(p *entity.People) PeopleDataResponse {
	return PeopleDataResponse{
		ID:       p.ID.String(),
		Role:     p.Role,
		Name:     p.Name,
		Phone:    p.Phone,
		Provider: p.Provider,
		OAuthKey: p.OAuthKey,
	}
}
