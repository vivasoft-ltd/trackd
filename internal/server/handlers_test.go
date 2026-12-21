package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vivasoft-ltd/trackd/config"
	"github.com/vivasoft-ltd/trackd/internal/domain"

	"github.com/google/uuid"
	"golang.org/x/net/websocket"
)

const testAppKey = "0123456789abcdef0123456789abcdef"

// unset methods panic, so a test fails loudly if it calls one
type fakeEntities struct {
	EntityService
	err  error
	slow bool // Member waits for the request deadline
}

func (f *fakeEntities) CreateGroup(_ context.Context, md map[string]any) (domain.Group, error) {
	return domain.Group{ID: testGroupID, Metadata: md}, f.err
}

func (f *fakeEntities) UpdateGroup(_ context.Context, g domain.Group) (domain.Group, error) {
	return g, f.err
}

func (f *fakeEntities) Member(ctx context.Context, _, _ uuid.UUID) (domain.Member, error) {
	if f.slow {
		<-ctx.Done()
		return domain.Member{}, ctx.Err()
	}
	return domain.Member{}, f.err
}

type fakePings struct {
	PingService
	err error
}

func (f *fakePings) RegisterPing(_ context.Context, p domain.Ping) (domain.Ping, error) {
	return p, f.err
}

type fakeTracker struct {
	pings        chan domain.Ping
	unsubscribed chan struct{}
}

func (f *fakeTracker) Subscribe(uuid.UUID) (<-chan domain.Ping, func()) {
	return f.pings, func() { close(f.unsubscribed) }
}

func testConfig(timeouts config.Timeouts) config.AppConfig {
	return config.AppConfig{AppKeyHeader: "AppKey", AppKeyValue: testAppKey, Timeouts: timeouts}
}

func newTestServer(ents *fakeEntities, pings *fakePings, tracker *fakeTracker) *Server {
	srv, err := New(testConfig(config.Timeouts{Shutdown: time.Second}), ents, pings, tracker)
	if err != nil {
		panic(err)
	}
	return srv
}

func TestServer_routes(t *testing.T) {
	t.Parallel()

	groupPath := "/group/" + testGroupID.String()
	memberPath := groupPath + "/member/" + testMemberID.String()
	pingBody := fmt.Sprintf(`{"member_id":%q,"group_id":%q,"lat":23.8,"lng":90.4}`, testMemberID, testGroupID)

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		noKey      bool
		ents       fakeEntities
		pings      fakePings
		wantStatus int
		wantBody   string
		wantHeader string
	}{
		{name: "missing app key", method: http.MethodGet, path: memberPath, noKey: true, wantStatus: http.StatusUnauthorized},
		{name: "bad track token", method: http.MethodGet, path: memberPath + "/track?token=bad", noKey: true, wantStatus: http.StatusUnauthorized},
		{name: "track token outside the track route", method: http.MethodGet, path: memberPath + "?token=x", noKey: true, wantStatus: http.StatusUnauthorized},
		{name: "create group", method: http.MethodPost, path: "/new/group", body: `{}`, wantStatus: http.StatusCreated, wantBody: testGroupID.String()},
		{name: "malformed json", method: http.MethodPost, path: "/new/group", body: `{`, wantStatus: http.StatusBadRequest},
		{name: "invalid path id", method: http.MethodDelete, path: "/group/not-a-uuid", wantStatus: http.StatusBadRequest},
		{name: "body id defaults to the path id", method: http.MethodPatch, path: groupPath, body: `{"metadata":{"a":1}}`, wantStatus: http.StatusOK},
		{name: "validation error explains why", method: http.MethodPost, path: "/new/ping", body: `{"lng":1}`, wantStatus: http.StatusBadRequest, wantBody: "group_id and member_id are required"},
		{name: "not found", method: http.MethodGet, path: memberPath, ents: fakeEntities{err: domain.ErrNotFound}, wantStatus: http.StatusNotFound},
		{name: "internal error is hidden", method: http.MethodGet, path: memberPath, ents: fakeEntities{err: errors.New("db password wrong")}, wantStatus: http.StatusInternalServerError, wantBody: `"msg":"internal server error"}`},
		{name: "timeout", method: http.MethodGet, path: memberPath, ents: fakeEntities{err: context.DeadlineExceeded}, wantStatus: http.StatusServiceUnavailable, wantBody: "request timed out"},
		{name: "queue full asks to retry", method: http.MethodPost, path: "/new/ping", body: pingBody, pings: fakePings{err: domain.ErrUnavailable}, wantStatus: http.StatusServiceUnavailable, wantHeader: "10"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ents, pings := tc.ents, tc.pings
			req := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if !tc.noKey {
				req.Header.Set("AppKey", testAppKey)
			}
			rec := httptest.NewRecorder()
			newTestServer(&ents, &pings, nil).Handler().ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tc.wantStatus, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body %s does not contain %q", rec.Body, tc.wantBody)
			}
			if got := rec.Header().Get("Retry-After"); got != tc.wantHeader {
				t.Errorf("Retry-After = %q, want %q", got, tc.wantHeader)
			}
		})
	}
}

func TestServer_requestTimeout(t *testing.T) {
	t.Parallel()

	srv, err := New(testConfig(config.Timeouts{Request: 20 * time.Millisecond}), &fakeEntities{slow: true}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("/group/%s/member/%s", testGroupID, testMemberID), nil)
	req.Header.Set("AppKey", testAppKey)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "request timed out") {
		t.Errorf("got %d %s, want 503 request timed out", rec.Code, rec.Body)
	}
}

// the stream must outlive the server write timeout
func TestServer_trackMember(t *testing.T) {
	t.Parallel()

	tracker := &fakeTracker{pings: make(chan domain.Ping, 1), unsubscribed: make(chan struct{})}
	timeouts := config.Timeouts{Read: 50 * time.Millisecond, Write: 50 * time.Millisecond, Request: 20 * time.Millisecond}
	srv, err := New(testConfig(timeouts), &fakeEntities{}, &fakePings{}, tracker)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(nil)
	ts.Config = srv.http
	ts.Start()
	defer ts.Close()

	token, _, err := srv.tokens.Issue(testGroupID, testMemberID)
	if err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("ws%s/group/%s/member/%s/track?token=%s", strings.TrimPrefix(ts.URL, "http"), testGroupID, testMemberID, token)
	ws, err := websocket.Dial(url, "", ts.URL) // no app key, only the token
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	time.Sleep(3 * timeouts.Write)
	tracker.pings <- domain.Ping{MemberID: testMemberID}
	_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
	var got domain.Ping
	if err := websocket.JSON.Receive(ws, &got); err != nil || got.MemberID != testMemberID {
		t.Fatalf("receive = %+v, %v; want a ping for %s", got, err, testMemberID)
	}

	_ = ws.Close()
	select {
	case <-tracker.unsubscribed:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not unsubscribe after the client left")
	}
}

func TestCheckTrackOrigin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		origin  string
		host    string
		wantErr bool
	}{
		{name: "non-browser client", host: "api.example.com"},
		{name: "same host", origin: "https://api.example.com", host: "api.example.com"},
		{name: "same host and port", origin: "http://api.example.com:8989", host: "api.example.com:8989"},
		{name: "different host", origin: "https://evil.example", host: "api.example.com", wantErr: true},
		{name: "different port", origin: "https://api.example.com:8443", host: "api.example.com", wantErr: true},
		{name: "null origin", origin: "null", host: "api.example.com", wantErr: true},
		{name: "non-http scheme", origin: "ftp://api.example.com", host: "api.example.com", wantErr: true},
		{name: "malformed origin", origin: "://", host: "api.example.com", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+tc.host+"/track", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if err := checkTrackOrigin(nil, req); (err != nil) != tc.wantErr {
				t.Errorf("checkTrackOrigin() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestServer_trackMember_rejectsCrossOrigin(t *testing.T) {
	t.Parallel()

	tracker := &fakeTracker{pings: make(chan domain.Ping), unsubscribed: make(chan struct{})}
	srv, err := New(testConfig(config.Timeouts{Shutdown: time.Second}), &fakeEntities{}, &fakePings{}, tracker)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(nil)
	ts.Config = srv.http
	ts.Start()
	defer ts.Close()

	token, _, err := srv.tokens.Issue(testGroupID, testMemberID)
	if err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("ws%s/group/%s/member/%s/track?token=%s", strings.TrimPrefix(ts.URL, "http"), testGroupID, testMemberID, token)
	if ws, err := websocket.Dial(url, "", "https://evil.example"); err == nil {
		_ = ws.Close()
		t.Fatal("cross-origin WebSocket was accepted")
	}
}

func TestServer_Run(t *testing.T) {
	t.Parallel()

	t.Run("stops on cancel", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := newTestServer(nil, nil, nil).Run(ctx); err != nil {
			t.Fatalf("Run() = %v, want nil", err)
		}
	})

	t.Run("reports a busy port", func(t *testing.T) {
		t.Parallel()

		l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()

		srv := newTestServer(nil, nil, nil)
		srv.http.Addr = l.Addr().String()
		if err := srv.Run(t.Context()); err == nil {
			t.Fatal("Run() = nil, want a bind error")
		}
	})
}
