package apperr_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Jacke/downsum/pkg/apperr"
)

func TestHTTPStatus(t *testing.T) {
	tests := []struct {
		code apperr.Code
		want int
	}{
		{apperr.CodeNotFound, http.StatusNotFound},
		{apperr.CodeUnauthorized, http.StatusUnauthorized},
		{apperr.CodeForbidden, http.StatusForbidden},
		{apperr.CodeValidation, http.StatusBadRequest},
		{apperr.CodeBadRequest, http.StatusBadRequest},
		{apperr.CodeConflict, http.StatusConflict},
		{apperr.CodeRateLimit, http.StatusTooManyRequests},
		{apperr.CodeInternal, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		e := apperr.New(tc.code, "test")
		if got := e.HTTPStatus(); got != tc.want {
			t.Errorf("Code %s: got %d, want %d", tc.code, got, tc.want)
		}
	}
}

func TestWrap(t *testing.T) {
	inner := errors.New("inner error")
	e := apperr.Wrap(apperr.CodeInternal, "outer", inner)

	if !errors.Is(e, inner) {
		t.Error("Wrap should preserve inner error via Unwrap")
	}
}

func TestIsCode(t *testing.T) {
	e := apperr.NotFound("not found")
	if !apperr.IsCode(e, apperr.CodeNotFound) {
		t.Error("IsCode should return true for matching code")
	}

	if apperr.IsCode(e, apperr.CodeInternal) {
		t.Error("IsCode should return false for non-matching code")
	}

	if apperr.IsCode(errors.New("plain"), apperr.CodeNotFound) {
		t.Error("IsCode should return false for non-AppError")
	}
}

func TestErrorString(t *testing.T) {
	e := apperr.New(apperr.CodeNotFound, "resource missing")

	s := e.Error()
	if s == "" {
		t.Error("Error() should not be empty")
	}

	inner := errors.New("db error")

	wrapped := apperr.Wrap(apperr.CodeInternal, "failed", inner)
	if s2 := wrapped.Error(); s2 == "" {
		t.Error("Error() with inner should not be empty")
	}
}
