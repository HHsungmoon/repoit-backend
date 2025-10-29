package dto

type CreateCourseRequest struct {
	Name            string `json:"name" binding:"required,min=1,max=60"`
	TeacherPersonID string `json:"teacher_person_id" binding:"required"` // UUID
}

type CourseResponse struct {
	ID              string `json:"id"`
	AcademyID       string `json:"academy_id"`
	Name            string `json:"name"`
	TeacherPersonID string `json:"teacher_person_id"`
}
