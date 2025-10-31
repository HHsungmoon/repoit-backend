package dto

// 반복 일정 생성: 기간 + 요일 + 시간
type CreateRepeatSchedulesRequest struct {
	StartDate string `json:"start_date" binding:"required"` // YYYY-MM-DD
	EndDate   string `json:"end_date"   binding:"required"` // YYYY-MM-DD
	// 요일: 1=Mon ... 7=Sun (예: 매주 화요일이면 [2])
	Weekdays  []int  `json:"weekdays"   binding:"required,min=1,dive,min=1,max=7"`
	StartTime string `json:"start_time" binding:"required"` // HH:MM 혹은 HH:MM:SS
	EndTime   string `json:"end_time"   binding:"required"` // HH:MM 혹은 HH:MM:SS
}

type CreateRepeatSchedulesResponse struct {
	Created int      `json:"created"`
	Skipped int      `json:"skipped"`         // 이미 존재해서 건너뛴 날짜 수
	Dates   []string `json:"dates,omitempty"` // 생성된 날짜 리스트(옵션)
}

// 단일 일정 생성
type CreateScheduleRequest struct {
	ClassDate     string  `json:"class_date"     binding:"required"` // YYYY-MM-DD
	StartTime     string  `json:"start_time"     binding:"required"` // HH:MM[:SS]
	EndTime       string  `json:"end_time"       binding:"required"` // HH:MM[:SS]
	HomeworkTitle *string `json:"homework_title,omitempty"`          // nullable
}

type ScheduleResponse struct {
	ID            string  `json:"id"`
	CourseID      string  `json:"course_id"`
	ClassDate     string  `json:"class_date"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
	HomeworkTitle *string `json:"homework_title,omitempty"`
	Canceled      bool    `json:"canceled"`
}

// 단일 일정 수정(부분)
type UpdateScheduleRequest struct {
	ClassDate     *string `json:"class_date,omitempty"` // YYYY-MM-DD
	StartTime     *string `json:"start_time,omitempty"` // HH:MM[:SS]
	EndTime       *string `json:"end_time,omitempty"`
	HomeworkTitle *string `json:"homework_title,omitempty"` // nullable set/clear
	Canceled      *bool   `json:"canceled,omitempty"`       // 취소 플래그
}
