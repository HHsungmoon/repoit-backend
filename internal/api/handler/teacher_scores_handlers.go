package handler

import (
	"strconv"
	"time"

	"Repoit/internal/core"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

// 점수 전용 핸들러
type TeacherScoresHandlers struct {
	Avc *service.AssessmentService
}

// @Summary     월간 평가 시드 생성(담당 교사)
// @Description YYYY-MM로 받은 월의 1일(YYYY-MM-01)을 month_start로 하여 수강생 전원 레코드를 멱등 생성합니다.
// @Tags        10. Teachers-Scores
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       ym       path string true "YYYY-MM"
// @Success     204 {object} core.Envelope
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/month-scores/{ym}/seed [post]
// @Security    Bearer
func (h *TeacherScoresHandlers) SeedMonthScores(c *gin.Context) {
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	teacherPID, err := entity.FromString(pidStr)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}

	courseID, err := entity.FromString(c.Param("courseId"))
	if err != nil {
		core.BadRequest(c, "invalid courseId")
		return
	}

	ym := c.Param("ym") // "YYYY-MM"
	t, err := time.ParseInLocation("2006-01", ym, time.Local)
	if err != nil {
		core.BadRequest(c, "invalid ym")
		return
	}
	monthStart := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")

	if err := h.Avc.SeedCourseMonthScores(c.Request.Context(), teacherPID, courseID, monthStart); err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can seed")
		default:
			core.InternalServerError(c, "failed to seed month scores")
		}
		return
	}
	core.NoContent(c)
}

// @Summary     학생 연간 평가 조회 (주/월 점수)
// @Description 코스/학생/연도를 지정하면 1~12월 점수를 모두 반환합니다(없으면 null).
// @Tags        10. Teachers-Scores
// @Produce     json
// @Param       courseId  path string true "course UUID"
// @Param       studentId path string true "student UUID"
// @Param       year      path int    true "연도 (예: 2025)"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.StudentYearScores}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/students/{studentId}/month-scores/{year} [get]
// @Security    Bearer
func (h *TeacherScoresHandlers) GetStudentYearScores(c *gin.Context) {
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	teacherPID, err := entity.FromString(pidStr)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}

	courseID, err := entity.FromString(c.Param("courseId"))
	if err != nil {
		core.BadRequest(c, "invalid courseId")
		return
	}
	studentID, err := entity.FromString(c.Param("studentId"))
	if err != nil {
		core.BadRequest(c, "invalid studentId")
		return
	}

	yearStr := c.Param("year")
	year, convErr := strconv.Atoi(yearStr)
	if convErr != nil || year < 1970 || year > 2100 {
		core.BadRequest(c, "invalid year")
		return
	}

	res, err := h.Avc.GetStudentYearScores(c.Request.Context(), teacherPID, courseID, studentID, year)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can view scores")
		default:
			core.InternalServerError(c, "failed to get scores")
		}
		return
	}
	core.OK(c, res)
}
