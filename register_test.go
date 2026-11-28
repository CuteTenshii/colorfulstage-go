package colorfulstage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeRegister stands in for POST user on the game API.
type fakeRegister struct {
	resp     userAPIResponse
	calls    int
	gotBody  userAPIRequest
	appVer   string
	assetVer string
}

func serveRegister(t *testing.T, g *fakeRegister) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		g.calls++
		g.appVer = r.Header.Get("X-App-Version")
		g.assetVer = r.Header.Get("X-Asset-Version")
		g.gotBody = readDecrypted(t, r)
		reply(t, w, g.resp)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func readDecrypted(t *testing.T, r *http.Request) userAPIRequest {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var out userAPIRequest
	if err := unpackResponse(raw, &out); err != nil {
		t.Fatalf("decrypt request body: %v", err)
	}
	return out
}

func TestRegisterReturnsIDAndCredential(t *testing.T) {
	// The server returns the credential as a JWT wrapping {credential, userId};
	// Register hands it back as-is (it is the Config.Credential value).
	g := &fakeRegister{resp: userAPIResponse{
		UserRegistration: userRegistration{UserID: 1700000000000001},
		Credential:       testCredentialJWT,
	}}
	c := serveRegister(t, g)

	got, err := c.Register(context.Background())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got.UserID != "1700000000000001" {
		t.Errorf("UserID = %q, want 1700000000000001", got.UserID)
	}
	if got.Credential != testCredentialJWT {
		t.Errorf("Credential = %q, want the credential JWT unchanged", got.Credential)
	}
	if g.calls != 1 {
		t.Errorf("POST user calls = %d, want 1", g.calls)
	}
	if g.appVer != "6.1.5" {
		t.Errorf("X-App-Version = %q, want 6.1.5", g.appVer)
	}
	// Registration carries no asset version: the client has not learned one yet.
	if g.assetVer != "" {
		t.Errorf("X-Asset-Version = %q, want it absent on registration", g.assetVer)
	}
	if g.gotBody.Platform != registrationPlatform {
		t.Errorf("request platform = %q, want %q", g.gotBody.Platform, registrationPlatform)
	}
}

func TestRegisterRejectsEmptyResponse(t *testing.T) {
	c := serveRegister(t, &fakeRegister{resp: userAPIResponse{}})

	if _, err := c.Register(context.Background()); err == nil {
		t.Error("want error when response has no credential")
	}
}

func TestRegisterNotConfigured(t *testing.T) {
	cfg := testConfig()
	cfg.DeviceID = ""
	c := New(cfg, nil)

	if _, err := c.Register(context.Background()); err != ErrNotConfigured {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
