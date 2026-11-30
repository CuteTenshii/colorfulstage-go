package colorfulstage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fakeGame stands in for the EN game API, speaking the same AES/MessagePack
// protocol as the real server. Like the real server, it rotates the session
// token on every profile response and answers any other token with 403.
type fakeGame struct {
	profile   UserProfileResponse
	notFound  bool
	forbidAll bool // answer every profile call with 403, whatever the token

	authCalls     int
	authToken     string   // token the last auth issued
	validToken    string   // the only token the next profile call accepts
	rotations     int      // tokens issued by profile responses
	issued        []string // every token issued, by auth or rotation, in order
	profileTokens []string // session token each profile call presented
}

func (g *fakeGame) handler(t *testing.T) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/auth"):
			g.authCalls++
			g.authToken = fmt.Sprintf("sess-auth-%d", g.authCalls)
			g.validToken = g.authToken
			g.issued = append(g.issued, g.authToken)
			reply(t, w, userAuthResponse{SessionToken: g.authToken, AssetVersion: "live-asset", DataVersion: "live-data"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/profile"):
			token := r.Header.Get("X-Session-Token")
			g.profileTokens = append(g.profileTokens, token)
			if g.forbidAll || token != g.validToken {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if g.notFound {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			g.rotations++
			g.validToken = fmt.Sprintf("sess-rotated-%d", g.rotations)
			g.issued = append(g.issued, g.validToken)
			w.Header().Set("X-Session-Token", g.validToken)
			reply(t, w, g.profile)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	return mux
}

func serveGame(t *testing.T, g *fakeGame) *Client {
	t.Helper()
	srv := httptest.NewServer(g.handler(t))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestGetProfileSignsInOnce(t *testing.T) {
	g := &fakeGame{profile: UserProfileResponse{User: User{UserID: 1, Name: "A"}}}
	c := serveGame(t, g)

	if _, err := c.GetProfile(context.Background(), "123456789012345"); err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if g.authCalls != 1 {
		t.Errorf("auth calls = %d, want 1", g.authCalls)
	}
	if len(g.profileTokens) != 1 || g.profileTokens[0] != g.authToken {
		t.Errorf("profile presented session tokens %q, want [%q]", g.profileTokens, g.authToken)
	}
}

func TestGetProfileFollowsRotatedSessionToken(t *testing.T) {
	g := &fakeGame{profile: UserProfileResponse{User: User{UserID: 1, Name: "A"}}}
	c := serveGame(t, g)

	for i := range 3 {
		if _, err := c.GetProfile(context.Background(), "100000000000002"); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}

	if g.authCalls != 1 {
		t.Errorf("auth calls = %d, want 1 (session should be cached)", g.authCalls)
	}
	// Each call must present the token the server issued just before it.
	if want := g.issued[:len(g.profileTokens)]; !reflect.DeepEqual(g.profileTokens, want) {
		t.Errorf("profile calls presented %q, want %q", g.profileTokens, want)
	}
}

func TestGetProfileSignsInAgainWhenTokenRejected(t *testing.T) {
	g := &fakeGame{profile: UserProfileResponse{User: User{UserID: 1, Name: "A"}}}
	c := serveGame(t, g)

	if _, err := c.GetProfile(context.Background(), "100000000000002"); err != nil {
		t.Fatalf("first call: %v", err)
	}
	g.validToken = "revoked-server-side"

	if _, err := c.GetProfile(context.Background(), "100000000000002"); err != nil {
		t.Fatalf("second call: %v", err)
	}
	if g.authCalls != 2 {
		t.Errorf("auth calls = %d, want 2 (one sign-in after the 403)", g.authCalls)
	}
	if last := g.profileTokens[len(g.profileTokens)-1]; last != g.authToken {
		t.Errorf("retry presented %q, want the fresh auth token %q", last, g.authToken)
	}
}

func TestGetProfileGivesUpAfterSecondRejection(t *testing.T) {
	g := &fakeGame{forbidAll: true}
	c := serveGame(t, g)

	_, err := c.GetProfile(context.Background(), "100000000000002")
	if !hasStatus(err, http.StatusForbidden) {
		t.Errorf("err = %v, want a 403 status error", err)
	}
	if g.authCalls != 2 {
		t.Errorf("auth calls = %d, want 2 (one retry, no loop)", g.authCalls)
	}
}

// memStore is an in-memory SessionStore shared by clients in the same test.
type memStore struct{ data []byte }

func (s *memStore) Get(context.Context) ([]byte, bool) { return s.data, s.data != nil }

func (s *memStore) Set(_ context.Context, data []byte, _ time.Duration) { s.data = data }

func (s *memStore) Clear(context.Context) { s.data = nil }

func TestRotatedSessionTokenIsSharedThroughStore(t *testing.T) {
	g := &fakeGame{profile: UserProfileResponse{User: User{UserID: 1, Name: "A"}}}
	srv := httptest.NewServer(g.handler(t))
	t.Cleanup(srv.Close)
	store := &memStore{}
	newClient := func() *Client {
		c := New(testConfig(), store)
		c.baseURL = srv.URL + "/"
		return c
	}

	if _, err := newClient().GetProfile(context.Background(), "100000000000002"); err != nil {
		t.Fatalf("first client: %v", err)
	}
	if _, err := newClient().GetProfile(context.Background(), "100000000000002"); err != nil {
		t.Fatalf("second client: %v", err)
	}

	if g.authCalls != 1 {
		t.Errorf("auth calls = %d, want 1 (second client should reuse the stored, rotated token)", g.authCalls)
	}
}

func TestGetProfileNotFound(t *testing.T) {
	c := serveGame(t, &fakeGame{notFound: true})

	_, err := c.GetProfile(context.Background(), "100000000000003")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
