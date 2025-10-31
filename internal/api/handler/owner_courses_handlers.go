package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"
	"context"

	"github.com/gin-gonic/gin"
)

type TPFinder interface {
	FindOwnerAcademyIDByPerson(ctx context.Context, personID entity.UUID) (entity.UUID, bool, error)
}

type OwnerCourseHandlers struct {
	CourseSvc *service.CourseService
	TPRepo    TPFinder // ✅ *repository.TeacherProfileRepository가 이 인터페이스를 만족
}

// @Summary     코스생성 (owner assigns teacher)
// @Description 오너가 담당 교사를 지정하여 코스를 생성합니다. academyId에 'me'를 넣으면 오너 학원 기준으로 생성합니다.
// @Tags        4. Owners->Student
// @Accept      json
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Param       body body dto.CreateCourseRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.CourseResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /owners/academies/{academyId}/courses [post]
// @Security    Bearer
func (h *OwnerCourseHandlers) CreateCourse(c *gin.Context) {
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

	// 표준 컨텍스트
	ctx := c.Request.Context() // ✅ gin.Context → context.Context

	// Path academyId
	aidParam := c.Param("academyId")
	var academyID entity.UUID
	if aidParam == "me" {
		// ✅ 인터페이스는 context.Context를 받음
		aid, ok, err := h.TPRepo.FindOwnerAcademyIDByPerson(ctx, ownerPID)
		if err != nil {
			core.InternalServerError(c, "failed to resolve academy")
			return
		}
		if !ok {
			core.Forbidden(c, "owner only")
			return
		}
		academyID = aid
	} else {
		aid, err := entity.FromString(aidParam)
		if err != nil {
			core.BadRequest(c, "invalid academyId")
			return
		}
		academyID = aid
	}

	var req dto.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	// ✅ 서비스도 context.Context 받도록 호출
	course, err := h.CourseSvc.CreateCourseAsOwner(ctx, ownerPID, academyID, req)
	if err != nil {
		switch err {
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		case service.ErrTeacherNotInAcademy:
			core.Forbidden(c, "teacher not in this academy")
		default:
			core.InternalServerError(c, "failed to create course")
		}
		return
	}

	res := dto.CourseResponse{
		ID:              course.ID.String(),
		AcademyID:       course.AcademyID.String(),
		Name:            course.Name,
		TeacherPersonID: course.TeacherPersonID.String(),
	}
	core.Created(c, res)
}

// 작은 헬퍼: repo 타입 추상화 없이 꺼내 쓰기
func (h *OwnerCourseHandlers) TPFindOwnerAcademy(c *gin.Context, pid entity.UUID) (entity.UUID, bool, error) {
	type finder interface {
		FindOwnerAcademyIDByPerson(ctx interface{}, personID entity.UUID) (entity.UUID, bool, error)
	}
	return h.TPRepo.(finder).FindOwnerAcademyIDByPerson(c, pid)
}
