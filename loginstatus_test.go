package colorfulstage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	// clientOwnMySekaiBody is the encrypted body the real game client sent on entering its own MySEKAI.
	clientOwnMySekaiBody = "6da18d739fcd34498edc567b11a598e55911dfa00ee6ef4465622492ba2dd229"
	// capturedLoginStatusResponse is the server's encrypted answer to it: an empty map.
	capturedLoginStatusResponse = "1f45c1e0af37e97536213c85762e08a3"
)

func TestSetLoginStatusSendsClientBody(t *testing.T) {
	var gotPath, gotToken string
	var gotBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("PUT /user/{id}/login-status", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = raw
		w.Header().Set("Content-Type", octetStream)
		_, _ = w.Write(mustDecodeHex(t, capturedLoginStatusResponse))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	if err := c.SetLoginStatus(context.Background(), LoginStatusOwnMySekai); err != nil {
		t.Fatalf("SetLoginStatus: %v", err)
	}
	if gotPath != "/user/100000000000001/login-status" {
		t.Errorf("path = %q, want the signed-in account's login status", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if want := mustDecodeHex(t, clientOwnMySekaiBody); !bytes.Equal(gotBody, want) {
		t.Errorf("body = %x, want the captured client body %x", gotBody, want)
	}
}

func TestSetLoginStatusNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if err := c.SetLoginStatus(context.Background(), LoginStatusOwnMySekai); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
