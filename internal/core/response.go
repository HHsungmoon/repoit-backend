package core

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Envelope: 공통 응답 래퍼
type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrBody    `json:"error,omitempty"`
}

type ErrBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func JSON(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Envelope{Success: true, Data: data})
}

func JSONError(c *gin.Context, status int, code, message string) {
	c.JSON(status, Envelope{
		Success: false,
		Error:   &ErrBody{Code: code, Message: message},
	})
}

// 헬퍼
func OK(c *gin.Context, data interface{})            { JSON(c, http.StatusOK, data) }
func Created(c *gin.Context, data interface{})       { JSON(c, http.StatusCreated, data) }
func NoContent(c *gin.Context)                       { c.Status(http.StatusNoContent) }
func BadRequest(c *gin.Context, msg string)          { JSONError(c, http.StatusBadRequest, "COMMON-0001", msg) }
func Unauthorized(c *gin.Context, msg string)        { JSONError(c, http.StatusUnauthorized, "COMMON-0002", msg) }
func Forbidden(c *gin.Context, msg string)           { JSONError(c, http.StatusForbidden, "COMMON-0003", msg) }
func NotFound(c *gin.Context, msg string)            { JSONError(c, http.StatusNotFound, "COMMON-0004", msg) }
func Conflict(c *gin.Context, msg string)            { JSONError(c, http.StatusConflict, "COMMON-0005", msg) }
func InternalServerError(c *gin.Context, msg string) { JSONError(c, http.StatusInternalServerError, "COMMON-9999", msg) }
