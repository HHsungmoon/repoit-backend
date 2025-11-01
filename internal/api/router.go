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
	adminH := wireAdminHandlers(db)
	ownerCourseH := wireOwnerCourseHandlers(db)
	ownerStuH := wireOwnerStudentHandlers(db)
	teacherSchH := wireTeacherSchedulesHandlers(db)
	teacherHW := wireTeacherHomeworksHandlers(db)
	teacherCoursesH := wireTeacherCoursesHandlers(db)
	teacherJW := wireTeacherJournalsWeekHandlers(db)
	teacherScoresH := wireTeacherScoresHandlers(db)

	// 공개 라우트
	pub := r.Group("/api/v1/public")
	{
		// 1. Auth
		pub.POST("/auth/login/phone", authH.LoginByPhone)

		// 2. 관리자가 학원 생성
		pub.POST("/admins/bootstrap", adminH.BootstrapAdmin)
		pub.POST("/admin/academies", adminH.CreateAcademyWithAdmin)
	}

	// 보호 라우트
	v1 := r.Group("/api/v1")
	if jwt != nil {
		v1.Use(jwt)
	}
	{
		// 1. Auth
		v1.POST("/auth/role", authH.SetRole)
		v1.GET("/people/me", authH.GetMyProfile)
		v1.POST("/teachers/academies/joinByCode", authH.JoinByCode)

		// 3. 학원 선생님 전체 조회, 수강과목 생성, 학생 수강 등록/해지
		v1.GET("/owners/academies/:academyId/teachers", ownerCourseH.ListAcademyTeachers)
		v1.POST("/owners/academies/:academyId/courses", ownerCourseH.CreateCourse)
		v1.POST("/owners/courses/:courseId/enrollments", ownerCourseH.Enroll)
		v1.DELETE("/owners/courses/:courseId/enrollments/:studentId", ownerCourseH.Unenroll)

		// 4. 학생 CRUD (오너 전용, academyId는 UUID 또는 "me")
		v1.POST("/owners/academies/:academyId/students", ownerStuH.Create)
		v1.GET("/owners/academies/:academyId/students", ownerStuH.List)
		v1.PATCH("/owners/academies/:academyId/students/:studentId", ownerStuH.Update)
		v1.DELETE("/owners/academies/:academyId/students/:studentId", ownerStuH.Delete)

		// ----- 선생님 영역
		v1.GET("/teachers/courses", teacherCoursesH.ListMine)
		v1.GET("/teachers/courses/:courseId", teacherCoursesH.GetMyCourseDetail)

		// 5. 수업 일정 생성, 수정, 삭제
		v1.POST("/teachers/courses/:courseId/schedules", teacherSchH.Create)
		v1.PATCH("/teachers/courses/:courseId/schedules", teacherSchH.UpdateByKey)
		v1.DELETE("/teachers/courses/:courseId/schedules", teacherSchH.DeleteByKey)

		// 6. 선생님이 과제 등록/수정/체크
		v1.POST("/teachers/courses/:courseId/homeworks", teacherHW.Create) // 공통 과제 등록
		// 개인과제 등록 API가 필요함..
		v1.PATCH("/teachers/homeworks/:homeworkId", teacherHW.Update)                                         // 과제 수정
		v1.PATCH("/teachers/homeworks/:homeworkId/submissions/:studentId/toggle", teacherHW.ToggleSubmission) // 과제 제출 체크
		v1.GET("/teachers/courses/:courseId/homeworks", teacherHW.ListByMonth)

		// 7. 주간, 월간 학생일지 생성 (담당 교사)
		v1.POST("/teachers/courses/:courseId/students/:studentId/journals/week", teacherJW.Create)
		v1.GET("/teachers/courses/:courseId/students/:studentId/journals/week", teacherJW.ListByMonth)

		// 8. 주간/월간 평가점수
		v1.POST("/teachers/courses/:courseId/month-scores/:ym/seed", teacherScoresH.SeedMonthScores) // 월간 평가 시드(수동)
		v1.GET("/teachers/courses/:courseId/students/:studentId/month-scores/:year", teacherScoresH.GetStudentYearScores)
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
