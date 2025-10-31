package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherJournalsWeekHandlers struct {
	Svc *service.TeacherJournalWeekService
}

// @Summary     주간 학생일지 생성 (담당 교사)
// @Description 스케줄 무관. 특정 코스 내 특정 학생의 해당 주 금요일 기준 일지를 생성합니다. (student_id, course_id, week_ending_date 유니크)
// @Tags        Teacher/JournalWeek
// @Accept      json
// @Produce     json
// @Param       courseId  path string true "course UUID"
// @Param       studentId path string true "student UUID"
// @Param       body      body dto.CreateWeekJournalRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.JournalWeekResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Failure     409 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/students/{studentId}/journals/week [post]
// @Security    Bearer
func (h *TeacherJournalsWeekHandlers) Create(c *gin.Context) {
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
	var req dto.CreateWeekJournalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	// Service
	out, err := h.Svc.Create(c.Request.Context(), teacherPID, courseID, studentID, req)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can create journal")
		case service.ErrStudentNotEnrolled:
			core.Forbidden(c, "student not enrolled in this course")
		case service.ErrWeekNotFriday:
			core.BadRequest(c, "week_ending_date must be Friday (YYYY-MM-DD)")
		case service.ErrJournalWeekExists:
			core.Conflict(c, "journal_week already exists for this student & course & week")
		default:
			core.InternalServerError(c, "failed to create week journal")
		}
		return
	}

	core.Created(c, out)
}

// @Summary   주간 학생일지 월간 조회(담당 교사)
// @Tags      Teacher/JournalWeek
// @Param     courseId     path  string true "course UUID"
// @Param     studentId    path  string true "student UUID"
// @Param     month_start  query string true "YYYY-MM-01"
// @Success   200 {object} core.Envelope{data=[]Repoit_internal_dto.JournalWeekResponse}
// @Failure   400,401,403,404 {object} core.Envelope
// @Router    /teachers/courses/{courseId}/students/{studentId}/journals/week [get]
// @Security  Bearer
func (h *TeacherJournalsWeekHandlers) ListByMonth(c *gin.Context) {
	// 인증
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

	// path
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

	// query
	ms := c.Query("month_start")
	if ms == "" {
		core.BadRequest(c, "month_start is required (YYYY-MM-01)")
		return
	}

	list, err := h.Svc.ListByMonth(c, teacherPID, courseID, studentID, ms)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only the assigned teacher can read week journals")
		case service.ErrStudentNotEnrolled:
			core.Forbidden(c, "student not enrolled in this course")
		default:
			core.InternalServerError(c, "failed to list week journals")
		}
		return
	}

	core.OK(c, list) // 비어 있어도 200 + []
}
