package colorfulstage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// serveSuite fakes sign-in plus suite/user/{id}, answering 403 for any id other than ownID as the real server does.
// It records each suite request's path and query.
func serveSuite(t *testing.T, ownID string, suite any, paths *[]string) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || !strings.HasSuffix(r.URL.Path, "/auth") {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		reply(t, w, userAuthResponse{SessionToken: "sess", AssetVersion: "live-asset", DataVersion: "live-data"})
	})
	mux.HandleFunc("/suite/user/", func(w http.ResponseWriter, r *http.Request) {
		*paths = append(*paths, r.URL.RequestURI())
		if r.Method != http.MethodGet || r.URL.Path != "/suite/user/"+ownID {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		reply(t, w, suite)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestGetSuiteRequestsOwnAccount(t *testing.T) {
	var paths []string
	c := serveSuite(t, "100000000000001", SuiteResponse{}, &paths)

	if _, err := c.GetSuite(context.Background()); err != nil {
		t.Fatalf("GetSuite: %v", err)
	}
	if !reflect.DeepEqual(paths, []string{"/suite/user/100000000000001"}) {
		t.Errorf("suite paths = %q, want the signed-in user's id once", paths)
	}
}

func TestGetSuiteForbidden(t *testing.T) {
	var paths []string
	c := serveSuite(t, "100000000000002", SuiteResponse{}, &paths)

	_, err := c.GetSuite(context.Background())
	if !hasStatus(err, http.StatusForbidden) {
		t.Errorf("err = %v, want a 403 status error", err)
	}
	if len(paths) != 2 {
		t.Errorf("suite requests = %d, want 2 (one retry after re-auth)", len(paths))
	}
}

func TestGetSuitePartialSendsNames(t *testing.T) {
	var paths []string
	c := serveSuite(t, "100000000000001", SuiteResponse{}, &paths)

	if _, err := c.GetSuite(context.Background(), SuiteKeyUserGamedata, SuiteKeyUserSubscriptions); err != nil {
		t.Fatalf("GetSuite: %v", err)
	}
	wantURI := "/suite/user/100000000000001?isForceAllReload=false&name=" + string(SuiteKeyUserGamedata) +
		"&name=" + string(SuiteKeyUserSubscriptions)
	if !reflect.DeepEqual(paths, []string{wantURI}) {
		t.Errorf("suite requests = %q, want %q", paths, wantURI)
	}
}
