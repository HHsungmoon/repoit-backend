package dto

type TeacherBrief struct {
	PersonID string  `json:"person_id"`
	Name     string  `json:"name"`
	Subject  *string `json:"subject,omitempty"`
	IsOwner  bool    `json:"is_owner"`
}
