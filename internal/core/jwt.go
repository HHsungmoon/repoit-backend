package core

import (
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// === 컨텍스트 키 & 헬퍼 (요청 전역 사용) ===
const (
	ContextKeyPersonID = "person_id"
	ContextKeyRole     = "role"
)

func GetPersonID(c *gin.Context) (string, bool) {
	v, ok := c.Get(ContextKeyPersonID)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok && s != ""
}

func GetRole(c *gin.Context) (string, bool) {
	v, ok := c.Get(ContextKeyRole)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok && s != ""
}

// === JWT 미들웨어 ===
type Claims struct {
	PID  string `json:"pid"`  // person_id (uuid 문자열 권장)
	Role string `json:"role"` // TEACHER | PARENT | (추가시 ADMIN 등)
	jwt.RegisteredClaims
}

// JWTMiddleware: Authorization: Bearer <token>
func JWTMiddleware() gin.HandlerFunc {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET not set")
	}

	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			Unauthorized(c, "토큰이 필요합니다.")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))
		if err != nil || !token.Valid {
			Unauthorized(c, "유효하지 않은 토큰입니다.")
			c.Abort()
			return
		}

		if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now()) {
			Unauthorized(c, "토큰이 만료되었습니다.")
			c.Abort()
			return
		}

		// 컨텍스트에 주입
		c.Set(ContextKeyPersonID, claims.PID)
		c.Set(ContextKeyRole, claims.Role)
		c.Next()
	}
}

// 선택: 역할 제한 미들웨어
func RequireTeacher() gin.HandlerFunc {
	return func(c *gin.Context) {
		if role, ok := GetRole(c); !ok || role != "TEACHER" {
			Forbidden(c, "교사 권한이 필요합니다.")
			c.Abort()
			return
		}
		c.Next()
	}
}
