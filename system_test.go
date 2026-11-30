package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// fakePublic stands in for the game's sign-in-free endpoints; any other request fails the test.
type fakePublic struct {
	system      SystemResponse
	information InformationResponse
	status      int // when set, every request fails with it

	requests     int
	sessionToken string
	installID    string
	hasInstallID bool
}

func servePublic(t *testing.T, g *fakePublic, cfg Config) *Client {
	t.Helper()
	mux := http.NewServeMux()
	handle := func(v any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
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
			reply(t, w, v)
		}
	}
	mux.HandleFunc("/system", handle(&g.system))
	mux.HandleFunc("/information", handle(&g.information))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", cfg)
}

func TestGetSystemDecodesWithoutAccount(t *testing.T) {
	g := &fakePublic{system: SystemResponse{
		AppVersions: []AppVersion{
			{AppVersion: "1.0.0", AppVersionStatus: "not_available", AssetVersion: "1.3.3.0",
				MultiPlayVersion: "miku", SystemProfile: "production"},
			{AppVersion: "6.1.6", AppVersionStatus: "available", AssetVersion: "6.1.50.30",
				MultiPlayVersion: "len", SystemProfile: "production"},
		},
		MaintenanceStatus: "maintenance_out",
		Profile:           "production",
		ServerDate:        1795882981710,
		Timezone:          "UTC",
	}}
	c := servePublic(t, g, Config{})

	got, err := c.GetSystem(context.Background())
	if err != nil {
		t.Fatalf("GetSystem: %v", err)
	}
	if !reflect.DeepEqual(got, g.system) {
		t.Errorf("system = %+v, want %+v", got, g.system)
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

func TestGetInformationDecodes(t *testing.T) {
	g := &fakePublic{information: InformationResponse{Informations: []Information{
		{ID: 3579, Seq: 1, DisplayOrder: 4636650, Title: "Character Exchange New Arrivals",
			Path:            "information/index.html?id=info_v1000_member-update_20261210",
			InformationType: "normal", InformationTag: "information", BrowseType: "internal", Platform: "all",
			StartAt: 1796932800000, EndAt: 1798790399000},
		{ID: 12, Seq: 2, DisplayOrder: 10, Title: "New Event", Path: "https://example.invalid/event",
			InformationType: "normal", InformationTag: "event", BrowseType: "external", Platform: "iOS",
			StartAt: 1600000000000, EndAt: 1600500000000, BannerAssetbundleName: strptr("banner_event_12")},
	}}}
	c := servePublic(t, g, Config{})

	got, err := c.GetInformation(context.Background())
	if err != nil {
		t.Fatalf("GetInformation: %v", err)
	}
	if !reflect.DeepEqual(got, g.information) {
		t.Errorf("information = %+v, want %+v", got, g.information)
	}
	if got.Informations[0].BannerAssetbundleName != nil {
		t.Errorf("BannerAssetbundleName = %q, want nil when the key is absent", *got.Informations[0].BannerAssetbundleName)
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
