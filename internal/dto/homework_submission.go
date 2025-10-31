package dto

// 학생별 제출 현황 단건(조회용)
// - 엔티티: entity.HomeworkSubmission (Submitted, SubmittedAt)
type HomeworkSubmissionItem struct {
	StudentID   string  `json:"student_id"`
	Submitted   bool    `json:"submitted"`
	SubmittedAt *string `json:"submitted_at,omitempty"`
}
