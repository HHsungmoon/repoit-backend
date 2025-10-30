package dto

// 학생별 제출 현황 단건(조회용)
// - 엔티티: entity.HomeworkSubmission (Submitted, SubmittedAt)
type HomeworkSubmissionItem struct {
	StudentID   string  `json:"student_id"`
	Submitted   bool    `json:"submitted"`
	SubmittedAt *string `json:"submitted_at,omitempty"` // RFC3339 등 문자열로 반환
}

// (선택) 과제별 제출 현황 응답(요약 카운트 포함하고 싶을 때)
type HomeworkSubmissionSummary struct {
	HomeworkID  string                   `json:"homework_id"`
	Total       int                      `json:"total"`
	Submitted   int                      `json:"submitted"`
	Pending     int                      `json:"pending"`
	Submissions []HomeworkSubmissionItem `json:"submissions,omitempty"`
}
