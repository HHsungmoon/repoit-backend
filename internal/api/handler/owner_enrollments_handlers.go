package handler

import (
	"context"
	"time"

	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type tpOwnerChecker interface {
	IsOwnerOfAcademy(ctx context.Context, personID, academyID entity.UUID) (bool, error)
}

type OwnerEnrollmentHandlers struct {
	Svc *service.EnrollmentService
	TP  tpOwnerChecker
}

// @Summary     Enroll student to course (owner)
// @Description 코스 소속 학원의 오너만 등록 가능. 학생과 코스는 같은 학원에 속해야 합니다.
// @Tags        Owners-Enrollments
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.EnrollStudentRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.EnrollmentResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /owners/courses/{courseId}/enrollments [post]
// @Security    Bearer
func (h *OwnerEnrollmentHandlers) Enroll(c *gin.Context) {
	// JWT
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	ownerPID, err := entity.FromString(pidStr)
	if err != nil {
		core.BadRequest(c, "invalid person_id")
		return
	}

	// Path courseId
	courseID, err := entity.FromString(c.Param("courseId"))
	if err != nil {
		core.BadRequest(c, "invalid courseId")
		return
	}

	var req dto.EnrollStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	en, err := h.Svc.Enroll(c.Request.Context(), ownerPID, courseID, req)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		case service.ErrStudentNotFound:
			core.NotFound(c, "student not found")
		case service.ErrCrossAcademyMismatch:
			core.Forbidden(c, "course and student academy mismatch")
		case service.ErrAlreadyEnrolled:
			core.Conflict(c, "already enrolled")
		default:
			core.InternalServerError(c, "failed to enroll")
		}
		return
	}

	var joined *string
	t := en.JoinedAt.Format(time.RFC3339)
	joined = &t

	core.Created(c, dto.EnrollmentResponse{
		CourseID:  en.CourseID.String(),
		StudentID: en.StudentID.String(),
		JoinedAt:  joined,
	})
}

// @Summary     Unenroll student from course (owner)
// @Tags        Owners-Enrollments
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       studentId path string true "student UUID"
// @Success     204 {object} core.Envelope
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /owners/courses/{courseId}/enrollments/{studentId} [delete]
// @Security    Bearer
func (h *OwnerEnrollmentHandlers) Unenroll(c *gin.Context) {
	// JWT
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	ownerPID, err := entity.FromString(pidStr)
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

	if err := h.Svc.Unenroll(c.Request.Context(), ownerPID, courseID, studentID); err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		case service.ErrNotEnrolled:
			core.NotFound(c, "enrollment not found")
		default:
			core.InternalServerError(c, "failed to unenroll")
		}
		return
	}
	core.NoContent(c)
}
