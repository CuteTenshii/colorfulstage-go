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

func TestCurrentVersion(t *testing.T) {
	listed := func(version, status, profile string) AppVersion {
		return AppVersion{AppVersion: version, AppVersionStatus: status, SystemProfile: profile}
	}
	tests := map[string]struct {
		builds  []AppVersion
		want    string
		wantErr bool
	}{
		"compared as numbers in any order": {
			builds: []AppVersion{
				listed("2.10.0", "available", "production"),
				listed("2.9.0", "available", "production"),
			},
			want: "2.10.0",
		},
		"skips unavailable builds": {
			builds: []AppVersion{
				listed("2.9.0", "available", "production"),
				listed("3.0.0", "not_available", "production"),
			},
			want: "2.9.0",
		},
		"skips other environments": {
			builds: []AppVersion{
				listed("2.9.0", "available", "production"),
				listed("3.0.0", "available", "staging"),
			},
			want: "2.9.0",
		},
		"none available": {
			builds:  []AppVersion{listed("2.9.0", "not_available", "production")},
			wantErr: true,
		},
		"malformed version": {
			builds:  []AppVersion{listed("3.x", "available", "production")},
			wantErr: true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := SystemResponse{Profile: "production", AppVersions: tt.builds}.CurrentVersion()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error: %t", err, tt.wantErr)
			}
			if got.AppVersion != tt.want {
				t.Errorf("CurrentVersion = %q, want %q", got.AppVersion, tt.want)
			}
		})
	}
}
