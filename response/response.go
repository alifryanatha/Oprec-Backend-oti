package response

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AppError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func BadRequest(msg string) error {
	return &AppError{StatusCode: http.StatusBadRequest, Message: msg}
}

func Unauthorized(msg string) error {
	return &AppError{StatusCode: http.StatusUnauthorized, Message: msg}
}

func Forbidden(msg string) error {
	return &AppError{StatusCode: http.StatusForbidden, Message: msg}
}

func NotFound(msg string) error {
	return &AppError{StatusCode: http.StatusNotFound, Message: msg}
}

func Conflict(msg string) error {
	return &AppError{StatusCode: http.StatusConflict, Message: msg}
}

func Internal(err error) error {
	return &AppError{
		StatusCode: http.StatusInternalServerError,
		Message:    "terjadi kesalahan pada server",
		Err:        err,
	}
}

func Success(c *gin.Context, status int, message string, data interface{}) {
	body := gin.H{
		"success": true,
		"message": message,
	}
	if data != nil {
		body["data"] = data
	}
	c.JSON(status, body)
}

func Error(c *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.StatusCode >= http.StatusInternalServerError && appErr.Err != nil {
			log.Printf("[ERROR] %s %s: %v", c.Request.Method, c.Request.URL.Path, appErr.Err)
		}
		c.JSON(appErr.StatusCode, gin.H{
			"success": false,
			"error":   appErr.Message,
		})
		return
	}

	log.Printf("[UNHANDLED ERROR] %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{
		"success": false,
		"error":   "terjadi kesalahan pada server",
	})
}

func ValidationError(c *gin.Context, err error) {
	if errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "request body tidak boleh kosong",
		})
		return
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		details := make(map[string]string, len(ve))
		for _, fe := range ve {
			field := strings.ToLower(fe.Field())
			switch fe.Tag() {
			case "required":
				details[field] = "wajib diisi"
			case "email":
				details[field] = "format email tidak valid"
			case "min":
				details[field] = fmt.Sprintf("minimal %s karakter", fe.Param())
			case "max":
				details[field] = fmt.Sprintf("maksimal %s karakter", fe.Param())
			case "oneof":
				details[field] = fmt.Sprintf("harus salah satu dari: %s", strings.ReplaceAll(fe.Param(), " ", ", "))
			default:
				details[field] = "nilai tidak valid"
			}
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "validasi input gagal",
			"details": details,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"error":   "format JSON tidak valid",
	})
}
