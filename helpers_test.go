package colorfulstage

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// testCredentialJWT is a synthetic credential JWT whose payload carries userId 100000000000001; the client decodes it
// as its user id.
const testCredentialJWT = "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9." +
	"eyJjcmVkZW50aWFsIjoiMTExMTExMTEtMjIyMi0zMzMzLTQ0NDQtNTU1NTU1NTU1NTU1IiwidXNlcklkIjoiMTAwMDAwMDAwMDAwMDAxIn0." +
	"Ecw7bBa1ju7T-87ZcurEXdgnoBtUmQ_Bz6k-gY5foZQ"

func testConfig() Config {
	return Config{
		Credential: testCredentialJWT,
		DeviceID:   "test-device",
	}
}

// newTestClient builds an in-process (no SessionStore) client pointed at baseURL.
func newTestClient(t *testing.T, baseURL string, cfg Config) *Client {
	t.Helper()
	c := New(cfg, nil)
	c.baseURL = baseURL
	return c
}

// reply writes v as an encrypted MessagePack body, as the game server would.
func reply(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	body, err := packRequest(v)
	if err != nil {
		t.Fatalf("encode reply: %v", err)
	}
	w.Header().Set("Content-Type", octetStream)
	_, _ = w.Write(body)
}

func mustDecodeHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("decode hex: %v", err)
	}
	return b
}

// capturedRequest is what a serveSignedIn endpoint saw of the client's last request to it.
type capturedRequest struct {
	method string
	uri    string // path plus query
	body   []byte // still encrypted
}

// serveSignedIn fakes sign-in plus the endpoints matching patterns, which record each request and answer with
// answer: a []byte is sent as is (a captured, already encrypted reply), nil sends no body, and anything else is
// encoded with reply.
func serveSignedIn(t *testing.T, answer any, patterns ...string) (*Client, *capturedRequest) {
	t.Helper()
	got := &capturedRequest{}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	endpoint := func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		*got = capturedRequest{method: r.Method, uri: r.URL.RequestURI(), body: body}
		switch a := answer.(type) {
		case nil:
		case []byte:
			w.Header().Set("Content-Type", octetStream)
			_, _ = w.Write(a)
		default:
			reply(t, w, a)
		}
	}
	for _, pattern := range patterns {
		mux.HandleFunc(pattern, endpoint)
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig()), got
}
