package dto

// 주간 학생일지 생성 요청
// - week_ending_date: 해당 주 금요일(YYYY-MM-DD)
type CreateWeekJournalRequest struct {
	WeekEndingDate string  `json:"week_ending_date" binding:"required"` // YYYY-MM-DD (금요일)
	Summary        *string `json:"summary,omitempty"        binding:"omitempty,max=500"`
	Note           *string `json:"note,omitempty"           binding:"omitempty,max=500"`
}

// 주간 학생일지 응답
type JournalWeekResponse struct {
	ID             string  `json:"id"`
	StudentID      string  `json:"student_id"`
	CourseID       string  `json:"course_id"`
	WeekEndingDate string  `json:"week_ending_date"`
	Summary        *string `json:"summary,omitempty"`
	Note           *string `json:"note,omitempty"`
}
