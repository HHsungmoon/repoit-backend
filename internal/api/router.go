package api

import (
	"net/http"

	_ "Repoit/internal/api/docs"
	"Repoit/internal/core"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Handlers struct{} // 다른 도메인 핸들러를 여기에 모아서 주입해도 됨.

// NewRouter: logger/CORS/JWT를 받아 라우팅 조립. DB 의존은 핸들러 생성에서 주입.
func NewRouter(logger *zap.Logger, allowOrigins []string, jwt gin.HandlerFunc, db *gorm.DB) *gin.Engine {
	r := gin.New()

	r.Use(core.RecoveryWithJSON())
	r.Use(core.GinZap(logger))
	core.UseCORS(r, core.CORSConfig{AllowOrigins: allowOrigins})

	// 헬스
	r.GET("/healthz", func(c *gin.Context) { core.OK(c, gin.H{"status": "ok"}) })

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ===== Auth 핸들러 주입 =====
	authH := wireAuthHandlers(db)
	peopleH := wirePeopleHandlers(db)
	adminH := wireAdminHandlers(db)
	teacherH := wireTeacherHandlers(db)
	ownerH := wireOwnerHandlers(db)
	ownerCourseH := wireOwnerCourseHandlers(db)
	ownerStuH := wireOwnerStudentHandlers(db)
	ownerEnrollH := wireOwnerEnrollmentHandlers(db)
	teacherSchH := wireTeacherSchedulesHandlers(db)
	teacherHW := wireTeacherHomeworksHandlers(db)
	teacherCoursesH := wireTeacherCoursesHandlers(db)
	teacherJW := wireTeacherJournalsWeekHandlers(db)
	teacherJM := wireTeacherJournalsMonthHandlers(db)

	// 공개 라우트
	pub := r.Group("/api/v1/public")
	{
		pub.POST("/auth/login/phone", authH.LoginByPhone)
		pub.POST("/admins/bootstrap", adminH.BootstrapAdmin)
		pub.POST("/admin/academies", adminH.CreateAcademyWithAdmin)
	}

	// 보호 라우트
	v1 := r.Group("/api/v1")
	if jwt != nil {
		v1.Use(jwt)
	}
	{
		v1.POST("/auth/role", authH.SetRole)

		// 예: me
		v1.GET("/me", func(c *gin.Context) {
			pid, _ := core.GetPersonID(c)
			role, _ := core.GetRole(c)
			core.OK(c, gin.H{"personId": pid, "role": role})
		})

		v1.GET("/people/me", peopleH.GetMyProfile)
		v1.POST("/teachers/academies/joinByCode", teacherH.JoinByCode)

		v1.GET("/owners/academies/:academyId/teachers", ownerH.ListAcademyTeachers)
		v1.POST("/owners/academies/:academyId/courses", ownerCourseH.CreateCourse)

		// 학생 CRUD (오너 전용, academyId는 UUID 또는 "me")
		v1.POST("/owners/academies/:academyId/students", ownerStuH.Create)
		v1.GET("/owners/academies/:academyId/students", ownerStuH.List)
		v1.PATCH("/owners/academies/:academyId/students/:studentId", ownerStuH.Update)
		v1.DELETE("/owners/academies/:academyId/students/:studentId", ownerStuH.Delete)

		// 3) 수강 등록/해지
		v1.POST("/owners/courses/:courseId/enrollments", ownerEnrollH.Enroll)
		v1.DELETE("/owners/courses/:courseId/enrollments/:studentId", ownerEnrollH.Unenroll)

		// 1) 반복 일정 생성, 단일 일정 생성, 수정
		v1.POST("/teachers/courses/:courseId/schedules:repeat", teacherSchH.CreateRepeat)
		v1.POST("/teachers/courses/:courseId/schedules", teacherSchH.CreateSingle)
		v1.PATCH("/teachers/schedules/:scheduleId", teacherSchH.UpdateSingle)
		v1.GET("/teachers/courses", teacherCoursesH.ListMine) // 9-4 추가

		//
		v1.POST("/teachers/courses/:courseId/homeworks", teacherHW.Create)                                    // 과제 등록
		v1.PATCH("/teachers/homeworks/:homeworkId", teacherHW.Update)                                         // 과제 수정
		v1.PATCH("/teachers/homeworks/:homeworkId/submissions/:studentId/toggle", teacherHW.ToggleSubmission) // 과제 제출 체크
		v1.GET("/teachers/courses/:courseId/homeworks", teacherHW.ListByMonth)

		// 주간, 월간 학생일지 생성 (담당 교사)
		v1.POST("/teachers/courses/:courseId/students/:studentId/journals/week", teacherJW.Create)
		v1.GET("/teachers/courses/:courseId/students/:studentId/journals/week", teacherJW.ListByMonth)

		v1.POST("/teachers/courses/:courseId/students/:studentId/journals/month", teacherJM.Create)
		v1.GET("/teachers/courses/:courseId/students/:studentId/journals/month", teacherJM.Get)

	}

	// 404/405 (Envelope로 통일)
	r.NoRoute(func(c *gin.Context) {
		core.NotFound(c, "route not found")
	})
	r.NoMethod(func(c *gin.Context) {
		core.JSONError(c, http.StatusMethodNotAllowed, "COMMON-0006", "method not allowed")
	})

	return r
}
