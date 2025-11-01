package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/entity"
	"Repoit/internal/service"
	"github.com/gin-gonic/gin"
)

type TeacherCoursesHandlers struct {
	Svc *service.TeacherCourseService
	Avc *service.AssessmentService
}

// @Summary     내 코스 목록 조회 (담당 교사)
// @Description JWT의 person_id와 course.teacher_person_id가 일치하는 코스 목록을 반환합니다.
// @Tags        5. Teachers-Courses
// @Produce     json
// @Success     200 {object} core.Envelope{data=[]Repoit_internal_dto.CourseBrief}
// @Failure     401 {object} core.Envelope
// @Router      /teachers/courses [get]
// @Security    Bearer
func (h *TeacherCoursesHandlers) ListMine(c *gin.Context) {
	pidStr, ok := core.GetPersonID(c)
	if !ok || pidStr == "" {
		core.Unauthorized(c, "token required")
		return
	}
	teacherPID, err := entity.FromString(pidStr)
	if err != nil {
		core.Unauthorized(c, "invalid token")
		return
	}

	res, err := h.Svc.ListMyCourses(c.Request.Context(), teacherPID)
	if err != nil {
		core.InternalServerError(c, "failed to list courses")
		return
	}
	core.OK(c, res)
}

// @Summary     내 코스 상세 조회 (요일/시간 포함)
// @Description 코스 ID로 상세정보(수업 요일/시간)를 조회합니다. 담당 교사만 조회 가능.
// @Tags        5. Teachers-Courses
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.CourseDetail}
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId} [get]
// @Security    Bearer
func (h *TeacherCoursesHandlers) GetMyCourseDetail(c *gin.Context) {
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

	res, err := h.Svc.GetMyCourseDetail(c.Request.Context(), teacherPID, courseID)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can view this course")
		default:
			core.InternalServerError(c, "failed to get course detail")
		}
		return
	}
	core.OK(c, res)
}
