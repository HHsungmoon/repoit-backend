package dto

// 1=월 ... 7=일
type ScheduleKey struct {
	ClassDay  uint8  `json:"class_day"  binding:"required,min=1,max=7"`
	StartTime string `json:"start_time" binding:"required"` // "HH:MM[:SS]"
	EndTime   string `json:"end_time"   binding:"required"` // "HH:MM[:SS]"
}

// 생성
type CreateScheduleRequest = ScheduleKey

// 변경: from(기존 키) -> to(새 키)
type UpdateScheduleRequest struct {
	From ScheduleKey `json:"from" binding:"required"`
	To   ScheduleKey `json:"to"   binding:"required"`
}

// 삭제: 키로 지정
type DeleteScheduleRequest = ScheduleKey

// 응답
type ScheduleResponse struct {
	ID        string `json:"id"`
	CourseID  string `json:"course_id"`
	ClassDay  uint8  `json:"class_day"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}
