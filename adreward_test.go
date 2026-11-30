package colorfulstage

import (
	"bytes"
	"context"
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

const (
	startAdRewardPattern = "POST /user/{id}/ad-reward-gl/{ad}"
	claimAdRewardPattern = "PUT /user/{id}/ad-reward-gl/{ad}"
)

func TestStartAdRewardSendsClientBodyAndDecodes(t *testing.T) {
	c, got := serveSignedIn(t, mustDecodeHex(t, capturedStartAdRewardResponse), startAdRewardPattern)

	resp, err := c.StartAdReward(context.Background(), 6)
	if err != nil {
		t.Fatalf("StartAdReward: %v", err)
	}
	if got.uri != "/user/100000000000001/ad-reward-gl/6" {
		t.Errorf("path = %q, want ad 6 under the signed-in account", got.uri)
	}
	if want := mustDecodeHex(t, clientStartAdRewardBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
	if want := (UserAdRewardGl{ID: 6, LastPlayStartAt: 1795999783495}); !reflect.DeepEqual(resp, want) {
		t.Errorf("ad reward = %+v, want %+v", resp, want)
	}
}

func TestClaimAdRewardSendsClientBodyAndDecodes(t *testing.T) {
	c, got := serveSignedIn(t, map[string]any{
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
	}, claimAdRewardPattern)

	resp, err := c.ClaimAdReward(context.Background(), 6, 10981)
	if err != nil {
		t.Fatalf("ClaimAdReward: %v", err)
	}
	if got.uri != "/user/100000000000001/ad-reward-gl/6" {
		t.Errorf("path = %q, want ad 6 under the signed-in account", got.uri)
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
	c, got := serveSignedIn(t, map[string]any{
		"updatedResources": map[string]any{"now": int64(1796000652376)},
		"obtainedRewards":  []map[string]any{},
	}, claimAdRewardPattern)

	resp, err := c.ClaimAdReward(context.Background(), 8, AdRewardNoShopItem)
	if err != nil {
		t.Fatalf("ClaimAdReward: %v", err)
	}
	if got.uri != "/user/100000000000001/ad-reward-gl/8" {
		t.Errorf("path = %q, want ad 8 under the signed-in account", got.uri)
	}
	if want := mustDecodeHex(t, clientClaimNoShopItemBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
	if len(resp.ObtainedRewards) != 0 {
		t.Errorf("obtained rewards = %+v, want none", resp.ObtainedRewards)
	}
}
