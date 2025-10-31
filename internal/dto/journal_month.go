package dto

// 월간 일지 생성 요청
// month_start: YYYY-MM-01 형식(그 달의 1일)
type CreateMonthJournalRequest struct {
	MonthStart string  `json:"month_start" binding:"required"` // YYYY-MM-01
	Summary    *string `json:"summary,omitempty" binding:"omitempty,max=1000"`
	Note       *string `json:"note,omitempty"    binding:"omitempty,max=1000"`
}

// 월간 일지 응답
type JournalMonthResponse struct {
	ID         string  `json:"id"`
	StudentID  string  `json:"student_id"`
	CourseID   string  `json:"course_id"`
	MonthStart string  `json:"month_start"` // YYYY-MM-01
	Summary    *string `json:"summary,omitempty"`
	Note       *string `json:"note,omitempty"`
}
