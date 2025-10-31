package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherCoursesHandlers struct {
	Svc *service.TeacherCourseService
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
