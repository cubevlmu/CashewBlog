package service

import (
	"fmt"
	"net/http"

	"github.com/cubevlmu/CashewBlog/internal/core"
	"github.com/gin-gonic/gin"
)

type ApiError struct {
	Status int
	Code   string
	Title  string
	Errors map[string][]string
	Extra  map[string]any
}

func (e *ApiError) Error() string {
	return e.Title
}

func ErrBadRequest(title string) error {
	return &ApiError{Status: http.StatusBadRequest, Code: "bad_request", Title: title}
}

func ErrValidation(errors map[string][]string) error {
	return &ApiError{
		Status: http.StatusBadRequest,
		Code:   "validation_failed",
		Title:  "One or more validation errors occurred.",
		Errors: errors,
	}
}

func ErrSingleValidation(field, msg string) error {
	return ErrValidation(map[string][]string{field: {msg}})
}

func ErrUnauthorized(title string) error {
	return &ApiError{Status: http.StatusUnauthorized, Code: "unauthorized", Title: title}
}

func ErrForbidden(title string) error {
	return &ApiError{Status: http.StatusForbidden, Code: "forbidden", Title: title}
}

func ErrNotFound(title string) error {
	return &ApiError{Status: http.StatusNotFound, Code: "not_found", Title: title}
}

func ErrConflict(code, title string, extra map[string]any) error {
	if code == "" {
		code = "invalid_state"
	}
	return &ApiError{Status: http.StatusConflict, Code: code, Title: title, Extra: extra}
}

func ErrSetupRequired() error {
	return &ApiError{Status: http.StatusServiceUnavailable, Code: "setup_required", Title: "CashewBlog has not been set up yet."}
}

func WriteProblem(c *gin.Context, status int, code, title string, extra map[string]any) {
	body := gin.H{
		"type":   fmt.Sprintf("https://httpstatuses.io/%d", status),
		"title":  title,
		"status": status,
		"error":  code,
	}
	for k, v := range extra {
		body[k] = v
	}
	c.AbortWithStatusJSON(status, body)
}

func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	if apiErr, ok := err.(*ApiError); ok {
		extra := make(map[string]any)
		for k, v := range apiErr.Extra {
			extra[k] = v
		}
		if len(apiErr.Errors) > 0 {
			extra["errors"] = apiErr.Errors
		}
		WriteProblem(c, apiErr.Status, apiErr.Code, apiErr.Title, extra)
		return
	}
	core.LogError("internal error (%s %s): %v", c.Request.Method, c.Request.URL.Path, err)
	WriteProblem(c, http.StatusInternalServerError, "internal_error", "An internal server error occurred.", nil)
}
