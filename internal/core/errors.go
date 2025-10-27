package core

import (
	"errors"

	"github.com/gin-gonic/gin"
)

// AppError: 도메인 전역 에러 타입
type AppError struct {
	Code    string // 예: STUDENT_NOT_FOUND
	Message string // 사용자 메시지
	Status  int    // http.Status...
}

func (e *AppError) Error() string { return e.Message }

func NewAppError(status int, code, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

// HandleError: 에러를 Envelope로 매핑
func HandleError(c *gin.Context, err error) {
	var app *AppError
	if errors.As(err, &app) {
		JSONError(c, app.Status, app.Code, app.Message)
		return
	}
	InternalServerError(c, "서버 내부 오류가 발생했습니다.")
}

// RecoveryWithJSON: panic 복구 + JSON 반환
func RecoveryWithJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				InternalServerError(c, "알 수 없는 오류가 발생했습니다.")
				c.Abort()
			}
		}()
		c.Next()
	}
}
