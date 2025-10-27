// Package main Repoit API.
//
// @title           Repoit API
// @version         1.0
// @description     학원/교사/학생/일지 MVP API
// @BasePath        /api/v1
// @schemes         http
// @securityDefinitions.apikey Bearer
// @in              header
// @name            Authorization
package main

import (
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"Repoit/internal/api"
	"Repoit/internal/core"

	"github.com/gin-gonic/gin"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	_ = godotenv.Load()
	// === 환경 변수 ===
	appEnv := getenv("APP_ENV", "dev") // dev|prod
	port := getenv("PORT", "8080")
	jwtSecret := getenv("JWT_SECRET", "")           // 필수
	mysqlDSN := getenv("MYSQL_DSN", "")             // 선택: core.OpenGorm 사용 시 필요
	originsCSV := getenv("CORS_ALLOW_ORIGINS", "*") // "http://localhost:3000,https://repoit.app"

	if jwtSecret == "" {
		panic("JWT_SECRET must be set")
	}
	_ = mysqlDSN // DB 붙일 때: db := core.OpenGorm(mysqlDSN)

	// === Gin 모드 ===
	if appEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	// === 로거 ===
	logger := core.NewZapLogger(appEnv)
	defer logger.Sync()

	// === CORS Origins ===
	var allowOrigins []string
	for _, o := range strings.Split(originsCSV, ",") {
		if s := strings.TrimSpace(o); s != "" {
			allowOrigins = append(allowOrigins, s)
		}
	}
	if len(allowOrigins) == 0 {
		allowOrigins = []string{"*"}
	}

	// === JWT 미들웨어 ===
	jwtMW := core.JWTMiddleware()

	// === 라우터 조립 ===
	r := api.NewRouter(logger, allowOrigins, jwtMW)

	// === 서버 기동 ===
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("▶ Repoit API listening on :%s (env=%s)\n", port, appEnv)
	log.Fatal(srv.ListenAndServe())
}
