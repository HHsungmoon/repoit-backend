package handler

import (
	"Repoit/internal/core"
	"Repoit/internal/dto"
	"Repoit/internal/entity"
	"Repoit/internal/service"

	"github.com/gin-gonic/gin"
)

type TeacherHomeworksHandlers struct {
	Svc *service.TeacherHomeworkService
}

// @Summary     과제 생성 (담당 교사)
// @Description 코스 담당 교사만 생성 가능. 생성 시점의 수강 학생 전원에 homework_submissions가 생성됩니다.
// @Tags        6. Teachers-homework
// @Accept      json
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       body body dto.CreateHomeworkRequest true "payload"
// @Success     201 {object} core.Envelope{data=Repoit_internal_dto.HomeworkResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/homeworks [post]
// @Security    Bearer
func (h *TeacherHomeworksHandlers) Create(c *gin.Context) {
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

	var req dto.CreateHomeworkRequest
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
			core.Forbidden(c, "only course teacher can create homework")
		default:
			core.InternalServerError(c, "failed to create homework")
		}
		return
	}

	core.Created(c, dto.HomeworkResponse{
		ID:       row.ID.String(),
		CourseID: row.CourseID.String(),
		HwDate:   row.HwDate,
		Content:  row.Content,
		Note:     row.Note,
	})
}

// @Summary     과제 수정 (담당 교사)
// @Tags        6. Teachers-homework
// @Accept      json
// @Produce     json
// @Param       homeworkId path string true "homework UUID"
// @Param       body body dto.UpdateHomeworkRequest true "payload"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.HomeworkResponse}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/homeworks/{homeworkId} [patch]
// @Security    Bearer
func (h *TeacherHomeworksHandlers) Update(c *gin.Context) {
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

	hwID, err := entity.FromString(c.Param("homeworkId"))
	if err != nil {
		core.BadRequest(c, "invalid homeworkId")
		return
	}

	var req dto.UpdateHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.BadRequest(c, "invalid body")
		return
	}

	row, err := h.Svc.Update(c.Request.Context(), teacherPID, hwID, req)
	if err != nil {
		switch err {
		case service.ErrHomeworkNotFound:
			core.NotFound(c, "homework not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can update homework")
		default:
			core.InternalServerError(c, "failed to update homework")
		}
		return
	}

	core.OK(c, dto.HomeworkResponse{
		ID:       row.ID.String(),
		CourseID: row.CourseID.String(),
		HwDate:   row.HwDate,
		Content:  row.Content,
		Note:     row.Note,
	})
}

// @Summary     학생의 과제 제출 체크 (담당 교사)
// @Description 현재 값이 false면 true(+submitted_at=now), true면 false(+submitted_at=null)로 토글합니다.
// @Tags        6. Teachers-homework
// @Produce     json
// @Param       homeworkId path string true "homework UUID"
// @Param       studentId  path string true "student UUID"
// @Success     200 {object} core.Envelope{data=Repoit_internal_dto.HomeworkSubmissionItem}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/homeworks/{homeworkId}/submissions/{studentId}:toggle [patch]
// @Security    Bearer
func (h *TeacherHomeworksHandlers) ToggleSubmission(c *gin.Context) {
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

	hwID, err := entity.FromString(c.Param("homeworkId"))
	if err != nil {
		core.BadRequest(c, "invalid homeworkId")
		return
	}

	stuID, err := entity.FromString(c.Param("studentId"))
	if err != nil {
		core.BadRequest(c, "invalid studentId")
		return
	}

	item, err := h.Svc.ToggleSubmission(c.Request.Context(), teacherPID, hwID, stuID)
	if err != nil {
		switch err {
		case service.ErrHomeworkNotFound:
			core.NotFound(c, "homework/submission not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can toggle submission")
		default:
			core.InternalServerError(c, "failed to toggle submission")
		}
		return
	}
	core.OK(c, item)
}

// @Summary     과제 월간 조회 (담당 교사)
// @Description month_ym=YYYY-MM 기준으로 한 달치 과제를 조회하고, 각 과제의 학생 제출 여부를 함께 반환합니다.
// @Tags        6. Teacher-Homeworks
// @Produce     json
// @Param       courseId path string true "course UUID"
// @Param       month_ym query string true "YYYY-MM"
// @Success     200 {object} core.Envelope{data=[]Repoit_internal_dto.HomeworkWithSubmissions}
// @Failure     400 {object} core.Envelope
// @Failure     401 {object} core.Envelope
// @Failure     403 {object} core.Envelope
// @Failure     404 {object} core.Envelope
// @Router      /teachers/courses/{courseId}/homeworks [get]
// @Security    Bearer
func (h *TeacherHomeworksHandlers) ListByMonth(c *gin.Context) {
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

	monthYM := c.Query("month_ym")
	if monthYM == "" {
		core.BadRequest(c, "month_ym is required (YYYY-MM)")
		return
	}

	list, err := h.Svc.ListByMonth(c, teacherPID, courseID, monthYM)
	if err != nil {
		switch err {
		case service.ErrCourseNotFound:
			core.NotFound(c, "course not found")
		case service.ErrNotCourseTeacher:
			core.Forbidden(c, "only course teacher can list homeworks")
		default:
			core.InternalServerError(c, "failed to list homeworks")
		}
		return
	}
	core.OK(c, list)
}
