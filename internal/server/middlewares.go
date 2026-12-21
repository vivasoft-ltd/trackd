package server

import (
	"crypto/subtle"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// the track route also takes a token in the query, browser websockets cannot set headers
func (s *Server) authenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if token := c.QueryParam(queryTrackToken); token != "" && c.Path() == routeTrackMember {
			if err := s.verifyTrackToken(c, token); err != nil {
				slog.Warn("track token rejected", "error", err)
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid track token")
			}
			return next(c)
		}

		key := c.Request().Header.Get(s.appKeyHeader)
		if subtle.ConstantTimeCompare([]byte(key), []byte(s.appKey)) != 1 {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid app key")
		}
		return next(c)
	}
}

func (s *Server) verifyTrackToken(c echo.Context, token string) error {
	groupID, err := uuid.Parse(c.Param(pathGroupID))
	if err != nil {
		return err
	}
	memberID, err := uuid.Parse(c.Param(pathMemberID))
	if err != nil {
		return err
	}
	return s.tokens.Verify(token, groupID, memberID)
}

func pathUUID(c echo.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, echo.NewHTTPError(http.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}

func memberPath(c echo.Context) (groupID, memberID uuid.UUID, err error) {
	if groupID, err = pathUUID(c, pathGroupID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	if memberID, err = pathUUID(c, pathMemberID); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return groupID, memberID, nil
}
