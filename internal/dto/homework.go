package dto

// 과제 생성 요청
// - 엔티티: homeworks (content, hw_date, note)
type CreateHomeworkRequest struct {
	HwDate  string  `json:"hw_date"  binding:"required"`        // YYYY-MM-DD
	Content string  `json:"content"  binding:"required,max=50"` // 과제/수업 내용
	Note    *string `json:"note,omitempty" binding:"omitempty,max=200"`
}

// 과제 수정 요청(부분 수정)
type UpdateHomeworkRequest struct {
	HwDate  *string `json:"hw_date,omitempty"` // YYYY-MM-DD
	Content *string `json:"content,omitempty"  binding:"omitempty,max=50"`
	Note    *string `json:"note,omitempty"     binding:"omitempty,max=200"` // nil=변경없음, ""=빈문자 저장
}

// 과제 단건 응답
type HomeworkResponse struct {
	ID       string  `json:"id"`
	CourseID string  `json:"course_id"`
	HwDate   string  `json:"hw_date"`
	Content  string  `json:"content"`
	Note     *string `json:"note,omitempty"`
}
