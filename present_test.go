package colorfulstage

import (
	"bytes"
	"context"
	"errors"
	"io"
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

// clientClaimPresentsBody is an encrypted present-claim body captured from the real game client, claiming three
// presents.
const clientClaimPresentsBody = "39aec9185995295aeed96bc770126ca2795ac7b289101b382fffe22b906f1bef" +
	"7863cd07477ea36be6ec049b906e1007f623e44d109996dcb13d96017dd24169" +
	"b66e2e16237aaf5c5d1380c1aa3dad052f1ab30970b441493a69301ef30587c4" +
	"3b240fbf7cabd400b857accd9ff49f3e93befd45ac179c4bfe074b68d1252900"

func TestClaimPresentsSendsClientBodyAndDecodes(t *testing.T) {
	var gotPath, gotToken string
	var gotBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("POST /user/{id}/present", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = raw
		// A raw map, so the jewel entry really omits resourceId.
		reply(t, w, map[string]any{
			"receivedUserPresents": []map[string]any{
				{
					"presentId": "p-jewel", "seq": uint64(9223370240861027413), "resourceType": "jewel",
					"resourceQuantity": 50, "expiredAt": int64(1798585748394), "reason": "Login bonus reward.",
					"receivedAt": int64(1795993748394),
				},
				{
					"presentId": "p-material", "seq": uint64(9223370240861027413), "resourceType": "material",
					"resourceId": 15, "resourceQuantity": 15, "expiredAt": int64(1798585748394),
					"reason": "Login bonus reward.", "receivedAt": int64(1795993748394),
				},
			},
			"updatedResources": map[string]any{
				"now":                    int64(1795993748394),
				"userPresents":           []any{},
				"userChargedCurrency":    map[string]any{"free": 13460, "paid": 0, "paidUnitPrices": []any{}},
				"userMaterials":          []map[string]any{{"materialId": 15, "quantity": 120}},
				"userBeginnerMissionV2s": []map[string]any{{"beginnerMissionV2Id": 1, "progress": 7, "isNewAchieved": true}},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.ClaimPresents(context.Background(),
		"2939a510-9c76-404f-8635-f0a00ba08db9",
		"47771961-13e1-4521-8dad-ac7f45168a73",
		"fdc536c2-10dd-435c-862f-413865756d87",
	)
	if err != nil {
		t.Fatalf("ClaimPresents: %v", err)
	}
	if gotPath != "/user/100000000000001/present" {
		t.Errorf("path = %q, want the signed-in account's id", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if want := mustDecodeHex(t, clientClaimPresentsBody); !bytes.Equal(gotBody, want) {
		t.Errorf("body = %x, want the captured client body %x", gotBody, want)
	}

	materialID, expires := 15, int64(1798585748394)
	want := ClaimPresentsResponse{
		ReceivedUserPresents: []UserPresentHistory{
			{
				PresentID: "p-jewel", Seq: 9223370240861027413, ResourceType: "jewel", ResourceQuantity: 50,
				ReceivedAt: 1795993748394, ExpiredAt: &expires, Reason: "Login bonus reward.",
			},
			{
				PresentID: "p-material", Seq: 9223370240861027413, ResourceType: "material", ResourceID: &materialID,
				ResourceQuantity: 15, ReceivedAt: 1795993748394, ExpiredAt: &expires, Reason: "Login bonus reward.",
			},
		},
		UpdatedResources: HomeUpdatedResources{
			Now:                    1795993748394,
			UserPresents:           []UserPresent{},
			UserChargedCurrency:    &UserChargedCurrency{Free: 13460, PaidUnitPrices: []map[string]any{}},
			UserMaterials:          []UserMaterial{{MaterialID: 15, Quantity: 120}},
			UserBeginnerMissionV2s: []UserBeginnerMissionV2{{BeginnerMissionV2ID: 1, Progress: 7, IsNewAchieved: true}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("claim = %+v, want %+v", got, want)
	}
}

func TestClaimPresentsRejectsNoIDs(t *testing.T) {
	var called bool
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { called = true }))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	if _, err := c.ClaimPresents(context.Background()); err == nil {
		t.Error("err = nil, want an error for an empty claim")
	}
	if called {
		t.Error("an empty claim reached the server")
	}
}

func TestClaimPresentsNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.ClaimPresents(context.Background(), "p-1"); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
