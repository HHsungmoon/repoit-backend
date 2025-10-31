package dto

type CreateHomeworkRequest struct {
	HwDate  string  `json:"hw_date"  binding:"required"`                    // YYYY-MM-DD
	Content string  `json:"content"  binding:"required,max=200"`            // 과제 내용(200자)
	HwTitle *string `json:"hw_title,omitempty" binding:"omitempty,max=200"` // 과제 제목/메모성 타이틀
}

// 과제 수정 요청(부분 수정)
type UpdateHomeworkRequest struct {
	HwDate  *string `json:"hw_date,omitempty"` // YYYY-MM-DD
	Content *string `json:"content,omitempty"  binding:"omitempty,max=200"`
	HwTitle *string `json:"hw_title,omitempty" binding:"omitempty,max=200"` // nil=변경없음, ""=빈문자 저장
}

// 응답 스키마들
type HomeworkResponse struct {
	ID       string  `json:"id"`
	CourseID string  `json:"course_id"`
	HwDate   string  `json:"hw_date"`
	Content  string  `json:"content"`
	HwTitle  *string `json:"hw_title,omitempty"`
	// 필요시 created_at 등 공통 필드 추가
}

type HomeworkWithSubmissions struct {
	ID       string  `json:"id"`
	CourseID string  `json:"course_id"`
	HwDate   string  `json:"hw_date"` // "YYYY-MM-DD"
	Content  string  `json:"content"`
	HwTitle  *string `json:"hw_title,omitempty"`

	// 각 과제에 대한 학생 제출 상태 리스트
	Submissions []HomeworkSubmissionItem `json:"submissions"`
}
