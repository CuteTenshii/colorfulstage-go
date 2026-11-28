package colorfulstage

import (
	"net/http"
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
