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

const (
	// clientStartAdRewardBody is the encrypted body the real game client sent when ad 6 began: a nil gameCharacterId.
	clientStartAdRewardBody = "09295123038be0b91268bebc4af3df09c694f88adc1e8bea0894965283511321"
	// capturedStartAdRewardResponse is the server's encrypted answer to it.
	capturedStartAdRewardResponse = "5720728ba1eeac2d090c3255304b9dd5ee711724084ee91fa5a99dd1b4be982e" +
		"6bf0a2b32c44356997aca10d69c432d2"
	// clientClaimAdRewardBody is the encrypted body the client sent once the ad finished: shop item 10981.
	clientClaimAdRewardBody = "a612ac485b40710575845423b9c9daf7"
	// clientClaimNoShopItemBody is the encrypted body the client sent to claim ad 8: shop item -1.
	clientClaimNoShopItemBody = "c7c8c43905c43437693a2469414de234"
)

type adRewardCapture struct {
	path, token string
	body        []byte
}

// serveAdReward fakes sign-in plus method on user/{id}/ad-reward-gl/{ad}, answering with respBody and recording the
// request into got.
func serveAdReward(t *testing.T, method string, respBody []byte, got *adRewardCapture) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc(method+" /user/{id}/ad-reward-gl/{ad}", func(w http.ResponseWriter, r *http.Request) {
		got.path = r.URL.Path
		got.token = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		got.body = raw
		w.Header().Set("Content-Type", octetStream)
		_, _ = w.Write(respBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestStartAdRewardSendsClientBodyAndDecodes(t *testing.T) {
	var got adRewardCapture
	c := serveAdReward(t, http.MethodPost, mustDecodeHex(t, capturedStartAdRewardResponse), &got)

	resp, err := c.StartAdReward(context.Background(), 6)
	if err != nil {
		t.Fatalf("StartAdReward: %v", err)
	}
	if got.path != "/user/100000000000001/ad-reward-gl/6" {
		t.Errorf("path = %q, want ad 6 under the signed-in account", got.path)
	}
	if got.token != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", got.token)
	}
	if want := mustDecodeHex(t, clientStartAdRewardBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
	if want := (UserAdRewardGl{ID: 6, LastPlayStartAt: 1795999783495}); !reflect.DeepEqual(resp, want) {
		t.Errorf("ad reward = %+v, want %+v", resp, want)
	}
}

func TestClaimAdRewardSendsClientBodyAndDecodes(t *testing.T) {
	respBody, err := packRequest(map[string]any{
		"updatedResources": map[string]any{
			"now":        int64(1795999803928),
			"userMusics": []map[string]any{{"musicId": 584}},
			"userShops": []map[string]any{{"shopId": 2, "userShopItems": []map[string]any{
				{"shopItemId": 10981, "status": "sold_out"},
			}}},
			"userAdRewardGls": []map[string]any{{
				"id": 6, "lastPlayStartAt": int64(1795999783495), "lastRewardedAt": int64(1795999783495),
				"dailyCount": 1,
			}},
		},
		"obtainedRewards": []map[string]any{{"resourceId": 584, "resourceType": "music", "quantity": 1}},
	})
	if err != nil {
		t.Fatalf("encode reply: %v", err)
	}
	var got adRewardCapture
	c := serveAdReward(t, http.MethodPut, respBody, &got)

	resp, err := c.ClaimAdReward(context.Background(), 6, 10981)
	if err != nil {
		t.Fatalf("ClaimAdReward: %v", err)
	}
	if got.path != "/user/100000000000001/ad-reward-gl/6" {
		t.Errorf("path = %q, want ad 6 under the signed-in account", got.path)
	}
	if want := mustDecodeHex(t, clientClaimAdRewardBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}

	musicID, rewardedAt := 584, int64(1795999783495)
	if want := []LiveReward{{ResourceType: "music", ResourceID: &musicID, Quantity: 1}}; !reflect.DeepEqual(
		resp.ObtainedRewards, want) {
		t.Errorf("obtained rewards = %+v, want %+v", resp.ObtainedRewards, want)
	}
	res := resp.UpdatedResources
	wantAd := []UserAdRewardGl{{ID: 6, LastPlayStartAt: rewardedAt, LastRewardedAt: &rewardedAt, DailyCount: 1}}
	if !reflect.DeepEqual(res.UserAdRewardGls, wantAd) {
		t.Errorf("ad rewards = %+v, want %+v", res.UserAdRewardGls, wantAd)
	}
	wantShops := []UserShop{{ShopID: 2, UserShopItems: []UserShopItem{{ShopItemID: 10981, Status: "sold_out"}}}}
	if !reflect.DeepEqual(res.UserShops, wantShops) {
		t.Errorf("shops = %+v, want %+v", res.UserShops, wantShops)
	}
	if want := []UserMusic{{MusicID: 584}}; !reflect.DeepEqual(res.UserMusics, want) {
		t.Errorf("musics = %+v, want %+v", res.UserMusics, want)
	}
}

func TestClaimAdRewardWithNoShopItemSendsClientBody(t *testing.T) {
	respBody, err := packRequest(map[string]any{
		"updatedResources": map[string]any{"now": int64(1796000652376)},
		"obtainedRewards":  []map[string]any{},
	})
	if err != nil {
		t.Fatalf("encode reply: %v", err)
	}
	var got adRewardCapture
	c := serveAdReward(t, http.MethodPut, respBody, &got)

	resp, err := c.ClaimAdReward(context.Background(), 8, AdRewardNoShopItem)
	if err != nil {
		t.Fatalf("ClaimAdReward: %v", err)
	}
	if got.path != "/user/100000000000001/ad-reward-gl/8" {
		t.Errorf("path = %q, want ad 8 under the signed-in account", got.path)
	}
	if want := mustDecodeHex(t, clientClaimNoShopItemBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
	if len(resp.ObtainedRewards) != 0 {
		t.Errorf("obtained rewards = %+v, want none", resp.ObtainedRewards)
	}
}

func TestAdRewardNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.StartAdReward(context.Background(), 6); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("StartAdReward err = %v, want ErrNotConfigured", err)
	}
	if _, err := c.ClaimAdReward(context.Background(), 6, 10981); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("ClaimAdReward err = %v, want ErrNotConfigured", err)
	}
}
