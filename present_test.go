package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetPresentHistoryRequestsOwnIDAndDecodes(t *testing.T) {
	var gotPath, gotToken string

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("GET /user/{id}/present/history", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		// A raw map, so the jewel entry really omits resourceId and resourceLevel. The live server sends seq as a
		// uint64 near the int64 limit.
		reply(t, w, map[string]any{"userPresentHistories": []map[string]any{
			{
				"presentId": "p-card", "seq": uint64(9223370000000000001), "resourceType": "card", "resourceId": 101,
				"resourceLevel": 1, "resourceQuantity": 1, "receivedAt": int64(1700000000000),
				"expiredAt": int64(1702592000000), "reason": "Login bonus reward.",
			},
			{
				"presentId": "p-jewel", "seq": uint64(9223370000000000002), "resourceType": "jewel",
				"resourceQuantity": 50, "receivedAt": int64(1700000001000), "reason": "Event reward.",
			},
		}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.GetPresentHistory(context.Background())
	if err != nil {
		t.Fatalf("GetPresentHistory: %v", err)
	}
	if gotPath != "/user/100000000000001/present/history" {
		t.Errorf("path = %q, want the signed-in account's id", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	cardID, level, expires := 101, 1, int64(1702592000000)
	want := PresentHistoryResponse{UserPresentHistories: []UserPresentHistory{
		{
			PresentID: "p-card", Seq: 9223370000000000001, ResourceType: "card", ResourceID: &cardID,
			ResourceLevel: &level, ResourceQuantity: 1, ReceivedAt: 1700000000000, ExpiredAt: &expires,
			Reason: "Login bonus reward.",
		},
		{
			PresentID: "p-jewel", Seq: 9223370000000000002, ResourceType: "jewel", ResourceQuantity: 50,
			ReceivedAt: 1700000001000, Reason: "Event reward.",
		},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("history = %+v, want %+v", got, want)
	}
}

func TestGetPresentHistoryNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.GetPresentHistory(context.Background()); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
