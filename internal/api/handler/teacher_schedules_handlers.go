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

// @Summary     수업시간 추가(요일+시작/종료)
// @Description 코스 담당 교사가 (class_day, start_time, end_time) 한 건을 추가합니다.
// @Tags        5. Teachers-Schedules
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.CreateScheduleRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.ScheduleResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Failure     409 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/schedules [post]
// @Security    Bearer
func (h *TeacherSchedulesHandlers) Create(c *gin.Context) {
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

	row, err := h.Svc.Create(c.Request.Context(), teacherPID, courseID, req)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can modify schedules")
		case service.ErrDuplicateSchedule:
			core.Conflict(c, "schedule already exists")
		default:
			core.InternalServerError(c, "failed to create schedule")
		}
		return
	}

	core.Created(c, dto.ScheduleResponse{
		ID:        row.ID.String(),
		CourseID:  row.CourseID.String(),
		ClassDay:  row.ClassDay,
		StartTime: row.StartTime,
		EndTime:   row.EndTime,
	})
}

// @Summary     수업시간 변경(키 기반)
// @Description from(기존) → to(새 키)로 변경합니다.
// @Tags        5. Teachers-Schedules
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.UpdateScheduleRequest true "payload"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.ScheduleResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Failure     409 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/schedules [patch]
// @Security    Bearer
func (h *TeacherSchedulesHandlers) UpdateByKey(c *gin.Context) {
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

	var req dto.UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	row, err := h.Svc.UpdateByKey(c.Request.Context(), teacherPID, courseID, req.From, req.To)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can modify schedules")
		case service.ErrScheduleNotFound:
			core.NotFound(c, "schedule not found")
		case service.ErrDuplicateSchedule:
			core.Conflict(c, "schedule already exists")
		default:
			core.InternalServerError(c, "failed to update schedule")
		}
		return
	}

	core.OK(c, dto.ScheduleResponse{
		ID:        row.ID.String(),
		CourseID:  row.CourseID.String(),
		ClassDay:  row.ClassDay,
		StartTime: row.StartTime,
		EndTime:   row.EndTime,
	})
}

// @Summary     수업시간 삭제(키 기반)
// @Description (class_day, start_time, end_time)로 지정한 1건을 삭제합니다.
// @Tags        5. Teachers-Schedules
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.DeleteScheduleRequest true "payload"
// @Success     204 {object} core.Envelope
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/schedules [delete]
// @Security    Bearer
func (h *TeacherSchedulesHandlers) DeleteByKey(c *gin.Context) {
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

	var req dto.DeleteScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	if err := h.Svc.DeleteByKey(c.Request.Context(), teacherPID, courseID, dto.ScheduleKey(req)); err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can modify schedules")
		case service.ErrScheduleNotFound:
			core.NotFound(c, "schedule not found")
		default:
			core.InternalServerError(c, "failed to delete schedule")
		}
		return
	}
	core.NoContent(c)
}
