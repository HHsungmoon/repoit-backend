package dto

// 1~12월 각각의 점수(널 가능)
type MonthScoreItem struct {
	Month      int  `json:"month"`                 // 1..12
	WeekScore1 *int `json:"weekscore_1,omitempty"` // NULL이면 미입력
	WeekScore2 *int `json:"weekscore_2,omitempty"`
	WeekScore3 *int `json:"weekscore_3,omitempty"`
	WeekScore4 *int `json:"weekscore_4,omitempty"`
	WeekScore5 *int `json:"weekscore_5,omitempty"`
	MonthScore *int `json:"monthscore,omitempty"`
}

// 연간 응답: 12개 고정
type StudentYearScores struct {
	StudentID string           `json:"student_id"`
	CourseID  string           `json:"course_id"`
	Year      int              `json:"year"`
	Scores    []MonthScoreItem `json:"scores"` // 길이 12, 1~12월
}
