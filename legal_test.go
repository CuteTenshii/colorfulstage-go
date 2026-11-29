package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// serveAgeInfo fakes sign-in plus GET user/na/{id}/legal/ageinfo, answering with resp and recording the request.
func serveAgeInfo(t *testing.T, resp map[string]any, gotPath, gotToken *string) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("GET /user/na/{id}/legal/ageinfo", func(w http.ResponseWriter, r *http.Request) {
		*gotPath = r.URL.Path
		*gotToken = r.Header.Get("X-Session-Token")
		reply(t, w, resp)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestGetAgeInfoRequestsOwnIDAndDecodes(t *testing.T) {
	var gotPath, gotToken string
	// Key order and wire widths as the live server sends them: the year as uint16, the rest as fixints.
	c := serveAgeInfo(t, map[string]any{
		"userId": int64(100000000000001), "yearOfBirth": uint16(2000), "monthOfBirth": int8(2),
		"dayOfBirth": int8(29), "age": int8(26),
	}, &gotPath, &gotToken)

	got, err := c.GetAgeInfo(context.Background())
	if err != nil {
		t.Fatalf("GetAgeInfo: %v", err)
	}
	if gotPath != "/user/na/100000000000001/legal/ageinfo" {
		t.Errorf("path = %q, want the na route with the signed-in account's id", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	year, month, day, age := 2000, 2, 29, 26
	want := AgeInfoResponse{
		UserID: 100000000000001, YearOfBirth: &year, MonthOfBirth: &month, DayOfBirth: &day, Age: &age,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("age info = %+v, want %+v", got, want)
	}
}

func TestGetAgeInfoWithoutBirthDateLeavesFieldsNil(t *testing.T) {
	var gotPath, gotToken string
	c := serveAgeInfo(t, map[string]any{"userId": int64(100000000000001)}, &gotPath, &gotToken)

	got, err := c.GetAgeInfo(context.Background())
	if err != nil {
		t.Fatalf("GetAgeInfo: %v", err)
	}
	if want := (AgeInfoResponse{UserID: 100000000000001}); !reflect.DeepEqual(got, want) {
		t.Errorf("age info = %+v, want only the user id", got)
	}
}

func TestGetAgeInfoNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.GetAgeInfo(context.Background()); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
