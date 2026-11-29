package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetInvitationsRequestsOwnIDAndDecodes(t *testing.T) {
	want := InvitationResponse{UserInvitations: []map[string]any{{"status": "accepted"}}}
	var gotPath, gotToken string

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("GET /user/{id}/invitation", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		reply(t, w, want)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.GetInvitations(context.Background())
	if err != nil {
		t.Fatalf("GetInvitations: %v", err)
	}
	if gotPath != "/user/100000000000001/invitation" {
		t.Errorf("path = %q, want the signed-in account's id", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("invitations = %+v, want %+v", got, want)
	}
}

func TestGetInvitationsNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.GetInvitations(context.Background()); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
