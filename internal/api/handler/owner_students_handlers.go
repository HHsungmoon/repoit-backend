package handler

import (
	"context"

	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

// TeacherProfileRepository 가 만족할 최소 인터페이스
type tpFinder interface {
	FindOwnerAcademyIDByPerson(ctx context.Context, personID entity.UUID) (entity.UUID, bool, error)
}

type OwnerStudentHandlers struct {
	Svc    *service.StudentService
	TPRepo tpFinder
}

// academyId = "me" 지원 헬퍼
func academyFromPathOrMe(h *OwnerStudentHandlers, c *gin.Context, ownerPID entity.UUID) (entity.UUID, bool) {
	aidParam := c.Param("academyId")
	if aidParam == "me" {
		aid, ok, err := h.TPRepo.FindOwnerAcademyIDByPerson(c.Request.Context(), ownerPID)
		if err != nil {
			core.InternalServerError(c, "failed to resolve academy")
			return entity.UUID{}, false
		}
		if !ok {
			core.Forbidden(c, "owner only")
			return entity.UUID{}, false
		}
		return aid, true
	}
	aid, err := entity.FromString(aidParam)
	if err != nil {
		core.BadRequest(c, "invalid academyId")
		return entity.UUID{}, false
	}
	return aid, true
}

// @Summary     Create student (owner)
// @Tags        Owners-Students
// @Accept      json
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Param       body body dto.CreateStudentRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.StudentResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Router      /owners/academies/{academyId}/students [post]
// @Security    Bearer
func (h *OwnerStudentHandlers) Create(c *gin.Context) {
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

	academyID, ok := academyFromPathOrMe(h, c, ownerPID)
	if !ok {
		return
	}

	var req dto.CreateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	stu, err := h.Svc.Create(c.Request.Context(), ownerPID, academyID, req)
	if err != nil {
		switch err {
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		case service.ErrTeacherNotInAcademy:
			core.Forbidden(c, "teacher not in academy")
		case service.ErrCodeConflict:
			core.Conflict(c, "code duplicated")
		default:
			core.InternalServerError(c, "failed to create student")
		}
		return
	}

	res := dto.StudentResponse{
		ID:              stu.ID.String(),
		AcademyID:       stu.AcademyID.String(),
		Name:            stu.Name,
		Birth:           stu.Birth,
		Code:            stu.Code,
		TeacherPersonID: stu.TeacherID.String(),
	}
	core.Created(c, res)
}

// @Summary     List students in academy (owner)
// @Tags        Owners-Students
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Success     200 {object} core.Envelope{data=[]Repoit_internal_dto.StudentResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Router      /owners/academies/{academyId}/students [get]
// @Security    Bearer
func (h *OwnerStudentHandlers) List(c *gin.Context) {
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

	academyID, ok := academyFromPathOrMe(h, c, ownerPID)
	if !ok {
		return
	}

	rows, err := h.Svc.List(c.Request.Context(), ownerPID, academyID)
	if err != nil {
		if err == service.ErrNotOwner {
			core.Forbidden(c, "owner only")
			return
		}
		core.InternalServerError(c, "failed to list students")
		return
	}

	out := make([]dto.StudentResponse, 0, len(rows))
	for _, s := range rows {
		out = append(out, dto.StudentResponse{
			ID:              s.ID.String(),
			AcademyID:       s.AcademyID.String(),
			Name:            s.Name,
			Birth:           s.Birth,
			Code:            s.Code,
			TeacherPersonID: s.TeacherID.String(),
		})
	}
	core.OK(c, out)
}

// @Summary     Update student (owner)
// @Tags        Owners-Students
// @Accept      json
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Param       studentId path string true "student UUID"
// @Param       body body dto.UpdateStudentRequest true "payload"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.StudentResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /owners/academies/{academyId}/students/{studentId} [patch]
// @Security    Bearer
func (h *OwnerStudentHandlers) Update(c *gin.Context) {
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

	academyID, ok := academyFromPathOrMe(h, c, ownerPID)
	if !ok {
		return
	}

	studentID, err := entity.FromString(c.Param("studentId"))
	if err != nil {
		core.BadRequest(c, "invalid studentId")
		return
	}

	var req dto.UpdateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	up, err := h.Svc.Update(c.Request.Context(), ownerPID, academyID, studentID, req)
	if err != nil {
		switch err {
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		case service.ErrTeacherNotInAcademy:
			core.Forbidden(c, "teacher not in academy")
		case service.ErrCodeConflict:
			core.Conflict(c, "code duplicated")
		case service.ErrStudentNotFound:
			core.NotFound(c, "student not found")
		default:
			core.InternalServerError(c, "failed to update student")
		}
		return
	}

	res := dto.StudentResponse{
		ID:              up.ID.String(),
		AcademyID:       up.AcademyID.String(),
		Name:            up.Name,
		Birth:           up.Birth,
		Code:            up.Code,
		TeacherPersonID: up.TeacherID.String(),
	}
	core.OK(c, res)
}

// @Summary     Delete student (soft) (owner)
// @Tags        Owners-Students
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Param       studentId path string true "student UUID"
// @Success     204 {object} core.Envelope
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /owners/academies/{academyId}/students/{studentId} [delete]
// @Security    Bearer
func (h *OwnerStudentHandlers) Delete(c *gin.Context) {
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

	academyID, ok := academyFromPathOrMe(h, c, ownerPID)
	if !ok {
		return
	}

	studentID, err := entity.FromString(c.Param("studentId"))
	if err != nil {
		core.BadRequest(c, "invalid studentId")
		return
	}

	err = h.Svc.Delete(c.Request.Context(), ownerPID, academyID, studentID)
	if err != nil {
		switch err {
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		case service.ErrStudentNotFound:
			core.NotFound(c, "student not found")
		default:
			core.InternalServerError(c, "failed to delete student")
		}
		return
	}
	core.NoContent(c)
}
