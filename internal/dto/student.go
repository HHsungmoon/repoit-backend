package dto

// POST /owners/academies/{academyId}/students
type CreateStudentRequest struct {
	Name            string  `json:"name" binding:"required,min=1,max=50"`
	Birth           *string `json:"birth,omitempty"` // "YYYY-MM-DD"
	Code            string  `json:"code"  binding:"required,len=6"`
	TeacherPersonID string  `json:"teacher_person_id" binding:"required"` // UUID
}

type StudentResponse struct {
	ID              string  `json:"id"`
	AcademyID       string  `json:"academy_id"`
	Name            string  `json:"name"`
	Birth           *string `json:"birth,omitempty"` // "YYYY-MM-DD"
	Code            string  `json:"code"`
	TeacherPersonID string  `json:"teacher_person_id"` // UUID
}

// PATCH /owners/academies/{academyId}/students/{studentId}
type UpdateStudentRequest struct {
	Name            *string `json:"name,omitempty"`
	Birth           *string `json:"birth,omitempty"`             // "YYYY-MM-DD"
	Code            *string `json:"code,omitempty"`              // len=6
	TeacherPersonID *string `json:"teacher_person_id,omitempty"` // UUID
}
