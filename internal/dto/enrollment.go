package dto

type EnrollStudentRequest struct {
	StudentID string `json:"student_id" binding:"required"` // UUID
}

type EnrollmentResponse struct {
	CourseID  string  `json:"course_id"`
	StudentID string  `json:"student_id"`
	JoinedAt  *string `json:"joined_at,omitempty"` // RFC3339
}
