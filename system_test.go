package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakePublic stands in for the game's sign-in-free endpoints; any other request fails the test.
type fakePublic struct {
	status int // when set, every request fails with it

	requests     int
	sessionToken string
	installID    string
	hasInstallID bool
}

func servePublic(t *testing.T, g *fakePublic, cfg Config) *Client {
	t.Helper()
	mux := http.NewServeMux()
	handle := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		g.requests++
		g.sessionToken = r.Header.Get("X-Session-Token")
		_, g.hasInstallID = r.Header["X-Install-Id"]
		g.installID = r.Header.Get("X-Install-Id")
		if g.status != 0 {
			w.WriteHeader(g.status)
			return
		}
		reply(t, w, map[string]any{})
	}
	mux.HandleFunc("/system", handle)
	mux.HandleFunc("/information", handle)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", cfg)
}

func TestGetSystemSkipsSignInWithoutAccount(t *testing.T) {
	g := &fakePublic{}
	c := servePublic(t, g, Config{})

	if _, err := c.GetSystem(context.Background()); err != nil {
		t.Fatalf("GetSystem: %v", err)
	}
	if g.requests != 1 {
		t.Errorf("requests = %d, want 1 (no sign-in)", g.requests)
	}
	if g.sessionToken != "" {
		t.Errorf("X-Session-Token = %q, want it absent", g.sessionToken)
	}
	if g.hasInstallID {
		t.Errorf("X-Install-Id = %q, want it absent with no device id", g.installID)
	}
}

func TestGetInformationSkipsSignInWithoutAccount(t *testing.T) {
	g := &fakePublic{}
	c := servePublic(t, g, Config{})

	if _, err := c.GetInformation(context.Background()); err != nil {
		t.Fatalf("GetInformation: %v", err)
	}
	if g.requests != 1 || g.sessionToken != "" {
		t.Errorf("requests = %d, token = %q; want one request with no session", g.requests, g.sessionToken)
	}
}

func TestGetSystemSendsInstallIDWhenConfigured(t *testing.T) {
	g := &fakePublic{}
	c := servePublic(t, g, testConfig())

	if _, err := c.GetSystem(context.Background()); err != nil {
		t.Fatalf("GetSystem: %v", err)
	}
	if g.installID != testConfig().DeviceID {
		t.Errorf("X-Install-Id = %q, want %q", g.installID, testConfig().DeviceID)
	}
	if g.requests != 1 {
		t.Errorf("requests = %d, want 1 (a configured client still skips sign-in)", g.requests)
	}
}

func TestGetSystemMaintenance(t *testing.T) {
	c := servePublic(t, &fakePublic{status: http.StatusServiceUnavailable}, Config{})

	_, err := c.GetSystem(context.Background())
	if !errors.Is(err, ErrMaintenance) {
		t.Errorf("err = %v, want ErrMaintenance", err)
	}
	var se *StatusError
	if !errors.As(err, &se) || se.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("err = %v, want a *StatusError with status 503", err)
	}
}
