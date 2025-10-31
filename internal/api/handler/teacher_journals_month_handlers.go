package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherJournalsMonthHandlers struct {
	Svc *service.TeacherJournalMonthService
}

// @Summary     월간 학생일지 생성 (담당 교사)
// @Tags        Teacher/JournalMonth
// @Param       courseId  path string true "course UUID"
// @Param       studentId path string true "student UUID"
// @Param       body body dto.CreateMonthJournalRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.JournalMonthResponse}
// @Failure     400,401,403,404,409 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/students/{studentId}/journals/month [post]
// @Security    Bearer
func (h *TeacherJournalsMonthHandlers) Create(c *gin.Context) {
	// JWT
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
	// Path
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
	// Body
	var req dto.CreateMonthJournalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid payload")
		return
	}
	out, err := h.Svc.Create(c, teacherPID, courseID, studentID, &req)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only the assigned teacher can write month journals")
		case service.ErrStudentNotEnrolled:
			core.Forbidden(c, "student not enrolled in this course")
		case service.ErrJournalMonthExists:
			core.Conflict(c, "journal_month already exists for this month")
		default:
			core.InternalServerError(c, "failed to create month journal")
		}
		return
	}
	core.Created(c, out)
}

// @Summary     월간 학생일지 조회 (담당 교사)
// @Tags        Teacher/JournalMonth
// @Param       courseId  path string true "course UUID"
// @Param       studentId path string true "student UUID"
// @Param       month_ym  query string true "YYYY-MM"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.JournalMonthResponse}
// @Failure     400,401,403,404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/students/{studentId}/journals/month [get]
// @Security    Bearer
func (h *TeacherJournalsMonthHandlers) Get(c *gin.Context) {
	// JWT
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
	// Path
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
	// Query: month_ym=YYYY-MM
	monthYM := c.Query("month_ym")
	if monthYM == "" {
		core.BadRequest(c, "month_ym is required (YYYY-MM)")
		return
	}
	out, err := h.Svc.Get(c, teacherPID, courseID, studentID, monthYM)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only the assigned teacher can read month journals")
		case service.ErrStudentNotEnrolled:
			core.Forbidden(c, "student not enrolled in this course")
		case service.ErrJournalMonthNotFound:
			// UX 요구: "아직 9월 일지 생성 전입니다"
			core.NotFound(c, monthYM+" 월 일지는 아직 생성되지 않았습니다.")
		default:
			core.InternalServerError(c, "failed to get month journal")
		}
		return
	}
	core.OK(c, out)
}
