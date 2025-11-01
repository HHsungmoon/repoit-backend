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

type ScheduleItem struct {
	ClassDay  uint8  `json:"class_day"`  // 1=월 ... 7=일
	StartTime string `json:"start_time"` // "HH:MM:SS"
	EndTime   string `json:"end_time"`   // "HH:MM:SS"
}

type CourseDetail struct {
	ID        string         `json:"id"`
	AcademyID string         `json:"academy_id"`
	Name      string         `json:"name"`
	Schedules []ScheduleItem `json:"schedules"`
}
