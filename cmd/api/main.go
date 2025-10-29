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
	"Repoit/internal/api/docs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"Repoit/internal/api"
	"Repoit/internal/core"

	"github.com/joho/godotenv"
)
import _ "Repoit/internal/api/docs"

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
func init() {
	docs.SwaggerInfo.BasePath = "/api/v1"
}
func main() {
	_ = godotenv.Load()

	appEnv := getenv("APP_ENV", "dev")
	port := getenv("PORT", "8080")
	jwtSecret := getenv("JWT_SECRET", "")
	mysqlDSN := getenv("MYSQL_DSN", "")
	originsCSV := getenv("CORS_ALLOW_ORIGINS", "*")

	if jwtSecret == "" {
		panic("JWT_SECRET must be set")
	}
	if mysqlDSN == "" {
		panic("MYSQL_DSN must be set")
	}

	logger := core.NewZapLogger(appEnv)
	defer logger.Sync()

	// DB
	db := core.OpenGorm(mysqlDSN)

	// CORS
	var allowOrigins []string
	for _, o := range strings.Split(originsCSV, ",") {
		if s := strings.TrimSpace(o); s != "" {
			allowOrigins = append(allowOrigins, s)
		}
	}
	if len(allowOrigins) == 0 {
		allowOrigins = []string{"*"}
	}

	// JWT 미들웨어
	jwtMW := core.JWTMiddleware()

	// 라우터
	r := api.NewRouter(logger, allowOrigins, jwtMW, db)

	srv := &http.Server{
		Addr: ":" + port, Handler: r, ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("▶ Repoit API listening on :%s (env=%s)\n", port, appEnv)
	log.Fatal(srv.ListenAndServe())
}
