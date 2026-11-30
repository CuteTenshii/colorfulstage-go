package colorfulstage

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetPresentHistoryRequestsOwnIDAndDecodes(t *testing.T) {
	// A raw map, so the jewel entry really omits resourceId and resourceLevel. The live server sends seq as a uint64
	// near the int64 limit.
	c, got := serveSignedIn(t, map[string]any{"userPresentHistories": []map[string]any{
		{
			"presentId": "p-card", "seq": uint64(9223370000000000001), "resourceType": "card", "resourceId": 101,
			"resourceLevel": 1, "resourceQuantity": 1, "receivedAt": int64(1700000000000),
			"expiredAt": int64(1702592000000), "reason": "Login bonus reward.",
		},
		{
			"presentId": "p-jewel", "seq": uint64(9223370000000000002), "resourceType": "jewel",
			"resourceQuantity": 50, "receivedAt": int64(1700000001000), "reason": "Event reward.",
		},
	}}, "GET /user/{id}/present/history")

	resp, err := c.GetPresentHistory(context.Background())
	if err != nil {
		t.Fatalf("GetPresentHistory: %v", err)
	}
	if got.uri != "/user/100000000000001/present/history" {
		t.Errorf("path = %q, want the signed-in account's id", got.uri)
	}
	want := PresentHistoryResponse{UserPresentHistories: []UserPresentHistory{
		{
			PresentID: "p-card", Seq: 9223370000000000001, ResourceType: "card", ResourceID: new(101),
			ResourceLevel: new(1), ResourceQuantity: 1, ReceivedAt: 1700000000000, ExpiredAt: new(int64(1702592000000)),
			Reason: "Login bonus reward.",
		},
		{
			PresentID: "p-jewel", Seq: 9223370000000000002, ResourceType: "jewel", ResourceQuantity: 50,
			ReceivedAt: 1700000001000, Reason: "Event reward.",
		},
	}}
	if !reflect.DeepEqual(resp, want) {
		t.Errorf("history = %+v, want %+v", resp, want)
	}
}

// clientClaimPresentsBody is an encrypted present-claim body captured from the real game client, claiming three
// presents.
const clientClaimPresentsBody = "39aec9185995295aeed96bc770126ca2795ac7b289101b382fffe22b906f1bef" +
	"7863cd07477ea36be6ec049b906e1007f623e44d109996dcb13d96017dd24169" +
	"b66e2e16237aaf5c5d1380c1aa3dad052f1ab30970b441493a69301ef30587c4" +
	"3b240fbf7cabd400b857accd9ff49f3e93befd45ac179c4bfe074b68d1252900"

func TestClaimPresentsSendsClientBodyAndDecodes(t *testing.T) {
	// A raw map, so the jewel entry really omits resourceId.
	c, got := serveSignedIn(t, map[string]any{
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
	}, "POST /user/{id}/present")

	resp, err := c.ClaimPresents(context.Background(),
		"2939a510-9c76-404f-8635-f0a00ba08db9",
		"47771961-13e1-4521-8dad-ac7f45168a73",
		"fdc536c2-10dd-435c-862f-413865756d87",
	)
	if err != nil {
		t.Fatalf("ClaimPresents: %v", err)
	}
	if got.uri != "/user/100000000000001/present" {
		t.Errorf("path = %q, want the signed-in account's id", got.uri)
	}
	if want := mustDecodeHex(t, clientClaimPresentsBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}

	expires := new(int64(1798585748394))
	want := ClaimPresentsResponse{
		ReceivedUserPresents: []UserPresentHistory{
			{
				PresentID: "p-jewel", Seq: 9223370240861027413, ResourceType: "jewel", ResourceQuantity: 50,
				ReceivedAt: 1795993748394, ExpiredAt: expires, Reason: "Login bonus reward.",
			},
			{
				PresentID: "p-material", Seq: 9223370240861027413, ResourceType: "material", ResourceID: new(15),
				ResourceQuantity: 15, ReceivedAt: 1795993748394, ExpiredAt: expires, Reason: "Login bonus reward.",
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
	if !reflect.DeepEqual(resp, want) {
		t.Errorf("claim = %+v, want %+v", resp, want)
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
