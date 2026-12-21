package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/net/websocket"
)

func (s *Server) createGroup(c echo.Context) error {
	var req domain.Group
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}

	g, err := s.entities.CreateGroup(c.Request().Context(), req.Metadata)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusCreated, g)
}

func (s *Server) updateGroup(c echo.Context) error {
	groupID, err := pathUUID(c, pathGroupID)
	if err != nil {
		return err
	}
	var req domain.Group
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := validateUpdateGroup(req, groupID); err != nil {
		return respondError(c, err)
	}

	g, err := s.entities.UpdateGroup(c.Request().Context(), req)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, g)
}

func (s *Server) deleteGroup(c echo.Context) error {
	groupID, err := pathUUID(c, pathGroupID)
	if err != nil {
		return err
	}

	if err := s.entities.DeleteGroup(c.Request().Context(), groupID); err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, messageResponse{Msg: "group deleted"})
}

func (s *Server) groupInfo(c echo.Context) error {
	groupID, err := pathUUID(c, pathGroupID)
	if err != nil {
		return err
	}
	var req domain.GroupInfo
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := validateGroupInfo(&req, groupID); err != nil {
		return respondError(c, err)
	}

	gi, err := s.entities.GroupInfo(c.Request().Context(), groupID, req.Pagination)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, gi)
}

func (s *Server) groupPings(c echo.Context) error {
	groupID, err := pathUUID(c, pathGroupID)
	if err != nil {
		return err
	}
	var req domain.GroupPings
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := validateGroupPings(&req, groupID); err != nil {
		return respondError(c, err)
	}

	gp, err := s.pings.GroupPings(c.Request().Context(), req)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, gp)
}

func (s *Server) addMember(c echo.Context) error {
	groupID, err := pathUUID(c, pathGroupID)
	if err != nil {
		return err
	}
	var req domain.Member
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := validateCreateMember(req, groupID); err != nil {
		return respondError(c, err)
	}

	m, err := s.entities.AddMember(c.Request().Context(), groupID, req.Metadata)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusCreated, m)
}

func (s *Server) member(c echo.Context) error {
	groupID, memberID, err := memberPath(c)
	if err != nil {
		return err
	}

	m, err := s.entities.Member(c.Request().Context(), groupID, memberID)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, m)
}

func (s *Server) updateMember(c echo.Context) error {
	groupID, memberID, err := memberPath(c)
	if err != nil {
		return err
	}
	var req domain.Member
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := validateUpdateMember(req, groupID, memberID); err != nil {
		return respondError(c, err)
	}

	if err := s.entities.UpdateMember(c.Request().Context(), groupID, memberID, req.Metadata); err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, messageResponse{Msg: "member updated"})
}

func (s *Server) deleteMember(c echo.Context) error {
	groupID, memberID, err := memberPath(c)
	if err != nil {
		return err
	}

	if err := s.entities.RemoveMember(c.Request().Context(), groupID, memberID); err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, messageResponse{Msg: "member removed"})
}

func (s *Server) memberPings(c echo.Context) error {
	groupID, memberID, err := memberPath(c)
	if err != nil {
		return err
	}
	var req domain.MemberPings
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := validateMemberPings(&req, groupID, memberID); err != nil {
		return respondError(c, err)
	}

	mp, err := s.pings.MemberPings(c.Request().Context(), req)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, mp)
}

func (s *Server) registerPing(c echo.Context) error {
	var req domain.Ping
	if err := c.Bind(&req); err != nil {
		return respondError(c, bindError(err))
	}
	if err := req.Validate(); err != nil {
		return respondError(c, err)
	}

	p, err := s.pings.RegisterPing(c.Request().Context(), req)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, p)
}

func (s *Server) issueTrackToken(c echo.Context) error {
	groupID, memberID, err := memberPath(c)
	if err != nil {
		return err
	}
	if _, err := s.entities.Member(c.Request().Context(), groupID, memberID); err != nil {
		return respondError(c, err)
	}

	token, exp, err := s.tokens.Issue(groupID, memberID)
	if err != nil {
		return respondError(c, err)
	}
	return c.JSON(http.StatusOK, trackTokenResponse{Token: token, ExpiresAt: exp})
}

func (s *Server) trackMember(c echo.Context) error {
	groupID, memberID, err := memberPath(c)
	if err != nil {
		return err
	}
	if _, err := s.entities.Member(c.Request().Context(), groupID, memberID); err != nil {
		return respondError(c, err)
	}

	websocket.Server{
		Handshake: checkTrackOrigin,
		Handler: func(ws *websocket.Conn) {
			ws.MaxPayloadBytes = trackMaxPayloadBytes
			s.streamPings(ws, memberID)
		},
	}.ServeHTTP(c.Response(), c.Request())
	return nil
}

// browsers send Origin; it must match the host the socket was opened on.
// non-browser clients send no Origin and authenticate with the AppKey header.
func checkTrackOrigin(_ *websocket.Config, req *http.Request) error {
	origin := req.Header.Get("Origin")
	if origin == "" {
		return nil
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || !strings.EqualFold(u.Host, req.Host) {
		return errors.New("origin not allowed")
	}
	return nil
}

func (s *Server) streamPings(ws *websocket.Conn, memberID uuid.UUID) {
	defer ws.Close()

	pings, unsubscribe := s.tracker.Subscribe(memberID)
	defer unsubscribe()

	// the client sends nothing, reading only tells us when it leaves
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		var msg []byte
		for websocket.Message.Receive(ws, &msg) == nil {
		}
	}()

	for {
		select {
		case <-gone:
			return
		case p, ok := <-pings:
			if !ok {
				return
			}
			data, err := json.Marshal(p)
			if err != nil {
				slog.Error("cannot encode ping", "member_id", memberID, "error", err)
				continue
			}
			if s.timeouts.Write > 0 {
				_ = ws.SetWriteDeadline(time.Now().Add(s.timeouts.Write))
			}
			if err := websocket.Message.Send(ws, data); err != nil {
				slog.Debug("websocket send failed", "member_id", memberID, "error", err)
				return
			}
		}
	}
}
