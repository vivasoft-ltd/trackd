package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/labstack/echo/v4"
)

type errorResponse struct {
	Msg   string `json:"msg"`
	Error string `json:"error,omitempty"`
}

type messageResponse struct {
	Msg string `json:"msg"`
}

type trackTokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// only 400 shows the error text. 5xx errors are logged here, once
func respondError(c echo.Context, err error) error {
	status, msg := errorStatus(err)
	resp := errorResponse{Msg: msg}

	switch {
	case status == http.StatusBadRequest:
		resp.Error = err.Error()
	case errors.Is(err, domain.ErrUnavailable):
		c.Response().Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
	case status >= http.StatusInternalServerError:
		req := c.Request()
		slog.ErrorContext(req.Context(), "request failed", "method", req.Method, "path", c.Path(), "error", err)
	}
	return c.JSON(status, resp)
}

func errorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest, "invalid request"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "forbidden request"
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized, "unauthorized request"
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, domain.ErrUnavailable):
		return http.StatusServiceUnavailable, "service unavailable"
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable, "request timed out"
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

func bindError(err error) error {
	return fmt.Errorf("%w: %w", domain.ErrValidation, err)
}
