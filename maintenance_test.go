package colorfulstage

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Real servers' encrypted answers to GET module-maintenance/{module}.
const (
	capturedMySekaiMaintenance = "daca6eafc573b2c134a106421674c94c97af26c1ec72f91e28815ce45408c78c" +
		"76e4169e6d30ef339f21eb38b8c8ebaf"
	capturedMySekaiRoomMaintenance = "daca6eafc573b2c134a106421674c94c3fa1f81049abaec70254d22ca81530d9" +
		"b11fd075bda8335efd96ce4bd209b560"
	capturedBillingShopMaintenance = "daca6eafc573b2c134a106421674c94c4697e92350fe4586f83eaa30d2dff611" +
		"9f1378d67533447fd4564cea8598fa9b"
)

// serveModuleMaintenance fakes sign-in plus GET module-maintenance/{module}, answering with body and recording the
// request.
func serveModuleMaintenance(t *testing.T, body []byte, gotPath, gotToken *string) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("GET /module-maintenance/{module}", func(w http.ResponseWriter, r *http.Request) {
		*gotPath = r.URL.Path
		*gotToken = r.Header.Get("X-Session-Token")
		w.Header().Set("Content-Type", octetStream)
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestGetModuleMaintenanceDecodesCapturedResponses(t *testing.T) {
	tests := []struct {
		module   ModuleMaintenanceType
		capture  string
		wantPath string
		wantType string
	}{
		{ModuleMySekai, capturedMySekaiMaintenance, "/module-maintenance/MYSEKAI", "mysekai"},
		{ModuleMySekaiRoom, capturedMySekaiRoomMaintenance, "/module-maintenance/MYSEKAI_ROOM", "mysekai_room"},
		{ModuleBillingShop, capturedBillingShopMaintenance, "/module-maintenance/BILLING_SHOP", "billing_shop"},
	}
	for _, tt := range tests {
		t.Run(string(tt.module), func(t *testing.T) {
			body, err := hex.DecodeString(tt.capture)
			if err != nil {
				t.Fatalf("decode capture: %v", err)
			}
			var gotPath, gotToken string
			c := serveModuleMaintenance(t, body, &gotPath, &gotToken)

			got, err := c.GetModuleMaintenance(context.Background(), tt.module)
			if err != nil {
				t.Fatalf("GetModuleMaintenance: %v", err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tt.wantPath)
			}
			if gotToken != "sess-1" {
				t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
			}
			if want := (ModuleMaintenanceResponse{ModuleMaintenanceType: tt.wantType}); got != want {
				t.Errorf("module maintenance = %+v, want %+v", got, want)
			}
		})
	}
}

func TestGetModuleMaintenanceReportsOngoing(t *testing.T) {
	body, err := packRequest(map[string]any{"moduleMaintenanceType": "mysekai", "isOngoing": true})
	if err != nil {
		t.Fatalf("encode reply: %v", err)
	}
	var gotPath, gotToken string
	c := serveModuleMaintenance(t, body, &gotPath, &gotToken)

	got, err := c.GetModuleMaintenance(context.Background(), ModuleMySekai)
	if err != nil {
		t.Fatalf("GetModuleMaintenance: %v", err)
	}
	if !got.IsOngoing {
		t.Errorf("IsOngoing = false, want true")
	}
}

func TestGetModuleMaintenanceNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.GetModuleMaintenance(context.Background(), ModuleMySekai); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
