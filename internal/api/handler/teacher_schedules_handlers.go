package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherSchedulesHandlers struct {
	Svc *service.TeacherScheduleService
}

// @Summary     Create repeating schedules (teacher)
// @Description 기간+요일+시간으로 하루 단위 회차를 반복 생성합니다. 이미 존재하는 날짜는 건너뜁니다.
// @Tags        Teachers-Schedules
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.CreateRepeatSchedulesRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.CreateRepeatSchedulesResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/schedules:repeat [post]
// @Security    Bearer
func (h *TeacherSchedulesHandlers) CreateRepeat(c *gin.Context) {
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

	var req dto.CreateRepeatSchedulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	res, err := h.Svc.CreateRepeat(c.Request.Context(), teacherPID, courseID, req)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can modify schedules")
		case service.ErrEndBeforeStart:
			core.BadRequest(c, "end date must be after or equal to start date")
		default:
			core.InternalServerError(c, "failed to create repeat schedules")
		}
		return
	}
	core.Created(c, res)
}

// @Summary     Create single schedule (teacher)
// @Tags        Teachers-Schedules
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.CreateScheduleRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.ScheduleResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/schedules [post]
// @Security    Bearer
func (h *TeacherSchedulesHandlers) CreateSingle(c *gin.Context) {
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

	var req dto.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	row, err := h.Svc.CreateSingle(c.Request.Context(), teacherPID, courseID, req)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can modify schedules")
		default:
			core.InternalServerError(c, "failed to create schedule")
		}
		return
	}

	core.Created(c, dto.ScheduleResponse{
		ID:            row.ID.String(),
		CourseID:      row.CourseID.String(),
		ClassDate:     row.ClassDate,
		StartTime:     row.StartTime,
		EndTime:       row.EndTime,
		HomeworkTitle: row.HomeworkTitle,
		Canceled:      row.Canceled,
	})
}

// @Summary     Update single schedule (teacher)
// @Tags        Teachers-Schedules
// @Accept      json
// @Produce     json
// @Param       scheduleId path string true "schedule UUID"
// @Param       body body dto.UpdateScheduleRequest true "payload"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.ScheduleResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/schedules/{scheduleId} [patch]
// @Security    Bearer
func (h *TeacherSchedulesHandlers) UpdateSingle(c *gin.Context) {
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

	scheduleID, err := entity.FromString(c.Param("scheduleId"))
	if err != nil {
		core.BadRequest(c, "invalid scheduleId")
		return
	}

	var req dto.UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	row, err := h.Svc.UpdateSingle(c.Request.Context(), teacherPID, scheduleID, req)
	if err != nil {
		switch err {
		case service.ErrScheduleNotFound:
			core.NotFound(c, "schedule not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can modify schedules")
		default:
			core.InternalServerError(c, "failed to update schedule")
		}
		return
	}

	core.OK(c, dto.ScheduleResponse{
		ID:            row.ID.String(),
		CourseID:      row.CourseID.String(),
		ClassDate:     row.ClassDate,
		StartTime:     row.StartTime,
		EndTime:       row.EndTime,
		HomeworkTitle: row.HomeworkTitle,
		Canceled:      row.Canceled,
	})
}
