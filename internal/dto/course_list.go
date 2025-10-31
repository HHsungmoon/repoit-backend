package dto

type CourseBrief struct {
	ID        string `json:"id"`
	AcademyID string `json:"academy_id"`
	Name      string `json:"name"`
	// 필요하면 여기에 subject, created_at 등 추가 가능
}
