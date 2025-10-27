package api

import (
	"net/http"

	"Repoit/internal/core"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

type Handlers struct{}

// NewRouter: 전역 미들웨어(zap, Recovery, CORS) + 공개/보호 라우트 조립
func NewRouter(logger *zap.Logger, allowOrigins []string, jwt gin.HandlerFunc) *gin.Engine {
	r := gin.New()

	// 공통 미들웨어
	r.Use(core.RecoveryWithJSON())
	r.Use(core.GinZap(logger))
	core.UseCORS(r, core.CORSConfig{AllowOrigins: allowOrigins})

	// 헬스
	r.GET("/healthz", func(c *gin.Context) {
		core.OK(c, gin.H{"status": "ok"})
	})

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 공개 라우트 (예: 로그인)
	pub := r.Group("/api/v1/public")
	{
		pub.POST("/auth/login", func(c *gin.Context) {
			// TODO: 실제 인증 로직 -> JWT 발급
			core.OK(c, gin.H{
				"accessToken": "dummy-token",
				"tokenType":   "Bearer",
			})
		})
	}

	// 보호 라우트 (JWT 필요)
	v1 := r.Group("/api/v1")
	if jwt != nil {
		v1.Use(jwt)
	}
	{
		// 토큰 컨텍스트 주입 확인
		v1.GET("/me", func(c *gin.Context) {
			pid, _ := core.GetPersonID(c)
			role, _ := core.GetRole(c)
			core.OK(c, gin.H{"personId": pid, "role": role})
		})

		// 교사 전용 라우트
		teacher := v1.Group("/teacher", core.RequireTeacher())
		{
			teacher.POST("/homeworks", func(c *gin.Context) {
				// TODO: Bind/Validate -> Tx(과제 + 학생 제출 생성)
				core.Created(c, gin.H{"id": "new-homework-id"})
			})
		}
	}

	// 404/405 (Envelope로 일관화)
	r.NoRoute(func(c *gin.Context) {
		core.NotFound(c, "route not found")
	})
	r.NoMethod(func(c *gin.Context) {
		core.JSONError(c, http.StatusMethodNotAllowed, "COMMON-0006", "method not allowed")
	})

	return r
}
