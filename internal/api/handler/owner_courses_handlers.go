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

// 외부에서 주입해줄 최소 인터페이스(이미 repo가 만족)
type TPFinder interface {
	FindOwnerAcademyIDByPerson(ctx context.Context, personID entity.UUID) (entity.UUID, bool, error)
}
type tpOwnerChecker interface {
	IsOwnerOfAcademy(ctx context.Context, personID, academyID entity.UUID) (bool, error)
}

// 통합: 코스 생성 + 수강 등록/해지 + 학원 소속 교사 조회
type OwnerCourseHandlers struct {
	CourseSvc  *service.CourseService
	EnrollSvc  *service.EnrollmentService
	TeacherSvc *service.TeacherService
	TPRepo     TPFinder       // owner의 학원 찾기(me 지원)
	TPChecker  tpOwnerChecker // 소유자 권한 확인(필요 시)
}

/* ===========================================
 *  1) 학원에 코스 등록 → 담당 선생님 배정
 * ===========================================*/

// @Summary     코스 생성 (오너가 담당 교사 지정)
// @Description 학원 오너가 담당 교사를 지정하여 코스를 생성합니다. academyId에 'me'를 넣으면 내 학원 기준으로 생성합니다.
// @Tags        03. Owner-Courses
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

	ctx := c.Request.Context()

	// academyId 경로 처리 ("me" 지원)
	aidParam := c.Param("academyId")
	var academyID entity.UUID
	if aidParam == "me" {
		aid, ok, err := h.TPRepo.FindOwnerAcademyIDByPerson(ctx, ownerPID)
		if err != nil {
			core.InternalServerError(c, "failed to resolve my academy")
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

/* ===========================================
 *  2) 학원의 학생을 수업에 등록 / 등록취소
 * ===========================================*/

// @Summary     수강 등록 (오너)
// @Description 코스 소속 학원의 오너만 등록 가능. 학생과 코스는 같은 학원이어야 합니다.
// @Tags        03. Owner-Courses
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.EnrollStudentRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.EnrollmentResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Failure     409 {object} core.Envelope
// @Router      /owners/courses/{courseId}/enrollments [post]
// @Security    Bearer
func (h *OwnerCourseHandlers) Enroll(c *gin.Context) {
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

	var req dto.EnrollStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	en, err := h.EnrollSvc.Enroll(c.Request.Context(), ownerPID, courseID, req)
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

// @Summary     수강 해지 (오너)
// @Description 코스에서 학생의 수강을 해지합니다.
// @Tags        03. Owner-Courses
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
func (h *OwnerCourseHandlers) Unenroll(c *gin.Context) {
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

	if err := h.EnrollSvc.Unenroll(c.Request.Context(), ownerPID, courseID, studentID); err != nil {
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

/* ===========================================
 *  3) 학원에 소속한 선생님 모두 조회
 * ===========================================*/

// @Summary     학원 교사 목록 조회 (오너)
// @Description 학원 오너가 해당 학원 소속 모든 교사를 조회합니다. academyId가 'me'면 내 학원 기준으로 조회합니다.
// @Tags        03. Owner-Courses
// @Produce     json
// @Param       academyId path string true "academy UUID or 'me'"
// @Success     200 {object} core.Envelope{data=[]Repoit_internal_dto.TeacherBrief}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Router      /owners/academies/{academyId}/teachers [get]
// @Security    Bearer
func (h *OwnerCourseHandlers) ListAcademyTeachers(c *gin.Context) {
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

	aidParam := c.Param("academyId")
	if aidParam == "me" {
		aid, ok, err := h.TPRepo.FindOwnerAcademyIDByPerson(c.Request.Context(), ownerPID)
		if err != nil {
			core.InternalServerError(c, "failed to resolve my academy")
			return
		}
		if !ok {
			core.Forbidden(c, "owner only")
			return
		}
		list, err := h.TeacherSvc.ListTeachersForOwner(c, ownerPID, aid)
		if err != nil {
			switch err {
			case service.ErrNotOwner:
				core.Forbidden(c, "owner only")
			default:
				core.InternalServerError(c, "failed to list teachers")
			}
			return
		}
		core.OK(c, list)
		return
	}

	aid, err := entity.FromString(aidParam)
	if err != nil {
		core.BadRequest(c, "invalid academyId")
		return
	}
	list, err := h.TeacherSvc.ListTeachersForOwner(c, ownerPID, aid)
	if err != nil {
		switch err {
		case service.ErrNotOwner:
			core.Forbidden(c, "owner only")
		default:
			core.InternalServerError(c, "failed to list teachers")
		}
		return
	}
	core.OK(c, list)
}
