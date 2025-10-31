package dto

type HomeworkSubmissionItem struct {
	StudentID      string  `json:"student_id"`
	Submitted      bool    `json:"submitted"`
	SubmittedAt    *string `json:"submitted_at,omitempty"`
	HasPrivateHw   bool    `json:"has_private_hw"`
	PrivateHwTitle *string `json:"private_hw_title,omitempty"`
}
