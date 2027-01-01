package httpapi

import (
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type ErrorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields"`
	RequestID string            `json:"request_id"`
}

// Error adalah bentuk tetap semua error API: {error:{code,message,fields,request_id}}.
type Error struct {
	Status int       `json:"-"`
	Detail ErrorBody `json:"error"`
}

func (e *Error) Error() string  { return e.Detail.Message }
func (e *Error) GetStatus() int { return e.Status }

func newError(status int, message string, errs ...error) huma.StatusError {
	fields := map[string]string{}
	for _, err := range errs {
		var detail *huma.ErrorDetail
		if errors.As(err, &detail) && detail.Location != "" {
			fields[detail.Location] = detail.Message
		}
	}

	// Panduan hanya memakai 400 untuk input yang salah, bukan 422.
	if status == http.StatusUnprocessableEntity {
		status = http.StatusBadRequest
	}

	return &Error{
		Status: status,
		Detail: ErrorBody{
			Code:    codeFor(status),
			Message: message,
			Fields:  fields,
		},
	}
}

func codeFor(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "invalid_request"
	case http.StatusUnauthorized:
		return "unauthorized"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusPreconditionFailed:
		return "precondition_failed"
	case http.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case http.StatusTooManyRequests:
		return "rate_limited"
	default:
		return "internal_error"
	}
}

// NewCodedError membuat error dengan kode kontrak sendiri, bukan kode bawaan dari status.
func NewCodedError(status int, code, message string) *Error {
	return &Error{Status: status, Detail: ErrorBody{Code: code, Message: message, Fields: map[string]string{}}}
}
