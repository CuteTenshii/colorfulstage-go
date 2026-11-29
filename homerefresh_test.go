package colorfulstage

import (
	"bytes"
	"context"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// Encrypted home/refresh bodies captured from the real game client: its full refresh and its lighter one.
const (
	clientFullRefreshBody = "8cdb75af808512537ad8fd79390f6f1f20b06ec047f73e5f19c8853d3ceaed22" +
		"b5683b14a497ed223b54865a1b6dac3295157aac4937cf4b25f84eadfeb9f49d" +
		"81ac91b0be1372fefa14d012da33fcf098dcadfcda0c5512c91d74d45e2ecd53" +
		"3dba579e216c28cc0c3246d49c6d8a8bb7f8c5036f0b0ab0aadbd79febf31c46" +
		"a2f60a8e190ba176784de3e706bc838106d1c50c68e4f228fcc89578c3958d76" +
		"46e5742f5a2e7fbc40f4db97137cc62bed3e7106fddd57206fb7cda9a648ee5e" +
		"bd4d9598a2a58c4e9727b2c3b3307085e90479646aaeaf7b6c8fc191954b41c0" +
		"c4f0063da613b640f335a3173c056104"
	clientLightRefreshBody = "8cdb75af808512537ad8fd79390f6f1fab15de70c3ff1630e820ea9b994e7718" +
		"cfa8cd3748b4f4646dd7860a49be392274b7af400e6986b2102dd6cb15e4518e" +
		"124de503d9a79b1a7bd75ff1d216c55e64992c590ced8a7f0b864e023c4e5740" +
		"77eae22a3bdd45f947ee322f9005ef52d2251899237de508dc179cbc03b50d06" +
		"0d352546bfc67b6f025913d2f19b058019f2997735733cfc46b97f0a6f4fc03c"
)

// fakeHome fakes sign-in plus PUT user/{ownID}/home/refresh, answering 403 for any other id as the real server does.
type fakeHome struct {
	ownID string
	resp  any

	method  string
	path    string
	token   string
	rawBody []byte
}

func serveHome(t *testing.T, g *fakeHome) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/auth") {
			reply(t, w, userAuthResponse{SessionToken: "sess", AssetVersion: "live-asset", DataVersion: "live-data"})
			return
		}
		g.method, g.path, g.token = r.Method, r.URL.Path, r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		g.rawBody = raw
		if r.URL.Path != "/user/"+g.ownID+"/home/refresh" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		reply(t, w, g.resp)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func mustDecodeHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("decode hex: %v", err)
	}
	return b
}

func TestHomeRefreshDefaultSendsClientFullBody(t *testing.T) {
	g := &fakeHome{ownID: "100000000000001", resp: HomeRefreshResponse{}}
	c := serveHome(t, g)

	if _, err := c.HomeRefresh(context.Background()); err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	if g.method != http.MethodPut || g.path != "/user/100000000000001/home/refresh" {
		t.Errorf("request = %s %s, want PUT on the own account's home/refresh", g.method, g.path)
	}
	if g.token != "sess" {
		t.Errorf("X-Session-Token = %q, want sess", g.token)
	}
	if want := mustDecodeHex(t, clientFullRefreshBody); !bytes.Equal(g.rawBody, want) {
		t.Errorf("body = %x\nwant the client's full refresh %x", g.rawBody, want)
	}
}

func TestHomeRefreshLightTypesSendClientLightBody(t *testing.T) {
	g := &fakeHome{ownID: "100000000000001", resp: HomeRefreshResponse{}}
	c := serveHome(t, g)

	if _, err := c.HomeRefresh(context.Background(), LightRefreshTypes()...); err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	if want := mustDecodeHex(t, clientLightRefreshBody); !bytes.Equal(g.rawBody, want) {
		t.Errorf("body = %x\nwant the client's light refresh %x", g.rawBody, want)
	}
}

func TestHomeRefreshSendsExactlyTheGivenTypes(t *testing.T) {
	g := &fakeHome{ownID: "100000000000001", resp: HomeRefreshResponse{}}
	c := serveHome(t, g)

	if _, err := c.HomeRefresh(context.Background(), RefreshLoginBonus, RefreshWebPayments); err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	var got map[string]any
	if err := unpackResponse(g.rawBody, &got); err != nil {
		t.Fatalf("decrypt request body: %v", err)
	}
	want := map[string]any{"refreshableTypes": []any{"login_bonus", "web_payments"}, "isAdult": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestHomeRefreshDecodesResponse(t *testing.T) {
	want := HomeRefreshResponse{
		UpdatedResources: HomeUpdatedResources{
			Now: 1795884066031,
			UserGamedata: &UserGamedata{
				UserID: 100000000000001, Name: "SEKAI Player", Rank: 1, Deck: 1, LastLoginAt: 1795884066031,
			},
			UserPresents: []UserPresent{{
				PresentID: "02b5e883-47ca-49fa-8877-bae0979c080e", Seq: 9223370240971816132, ResourceType: "music",
				ResourceID: intptr(310), ResourceQuantity: 1, Reason: "Gift of event song", GrantedAt: 1795882959675,
			}},
			UserLoginBonuses: []UserLoginBonus{{
				UserID: 100000000000001, LoginBonusID: 1227, LoginBonusType: "limited", Progress: 1,
				ReceivedAt: 1795884066031, DisplayTexts: []any{},
			}},
			UserHonorMissions: []UserHonorMission{
				{HonorMissionType: "collect_stamp", Progress: 11, AchievedMissionIDs: []any{}},
			},
			UserInformations: []Information{{
				ID: 3, Seq: 9970, DisplayOrder: 1, Title: "Virtual Live", Path: "information/index.html?id=x",
				InformationType: "normal", InformationTag: "information", BrowseType: "internal", Platform: "all",
				StartAt: 1601467200000, EndAt: 1602237599000, BannerAssetbundleName: strptr("banner_virtuallive1"),
			}},
			UnreadUserTopics: []UserTopic{{UserID: 100000000000001, TopicID: 50001, TopicStatus: "unread"}},
			UserHomeBanners: []UserHomeBanner{{
				HomeBannerID: 48, HomeBannerType: "general", Seq: 9998, Name: "Welcome", AssetbundleName: "banner1",
				TransitionDestinationType: "virtual_live", TransitionDestinationID: intptr(20001),
				StartAt: 1601496000000, EndAt: 4102473599000,
			}},
			UserRecommendgls: []UserRecommendgl{{
				RecommendglID: 637, Seq: 100, Name: "Gacha Information", AssetbundleName: "recommendation_gacha861",
				Frequency: "once", TransitionDestinationType: "gacha", TransitionDestinationID: 861,
				StartAt: 1795204800000, EndAt: 1796068799000,
			}},
			UserGachaCeilExchanges: []UserGachaCeilExchange{
				{UserID: 100000000000001, GachaCeilExchangeID: 1899, ExchangeStatus: "exchangeable"},
			},
			UserMaterialExchanges: []UserMaterialExchange{{
				UserID: 100000000000001, MaterialExchangeID: 44, ExchangeStatus: "exchangeable",
				ExchangeRemaining: intptr(15), RefreshedAt: int64ptr(1796112000000),
			}},
			UserHomeBillingShopDailyRandomItems: []UserHomeBillingShopDailyRandomItem{{
				Seq: 1, BillingShopItemID: 60003, HomeBillingShopItemChildGlID: 3,
				StartAt: 1795867200000, EndAt: 1795953600000,
			}},
			UserRankMatchResult: &UserRankMatchResult{LiveStatus: "none"},
			UserViewableAppeal:  &UserViewableAppeal{AppealIDs: []int{1}},
		},
		UserLoginBonuses: []UserLoginBonus{{
			UserID: 100000000000001, LoginBonusID: 1, LoginBonusType: "normal", Progress: 1,
			ReceivedAt: 1795884066031, DisplayTexts: []any{},
		}},
		NewPendingUserFriends:   []map[string]any{},
		ShouldReflectWebPayment: true,
	}
	c := serveHome(t, &fakeHome{ownID: "100000000000001", resp: want})

	got, err := c.HomeRefresh(context.Background())
	if err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %+v\nwant %+v", got, want)
	}
}

// The server sends only changed resources; an absent key must stay nil, apart from a key sent empty.
func TestHomeRefreshTellsAbsentFromEmpty(t *testing.T) {
	resp := map[string]any{
		"updatedResources": map[string]any{"now": int64(1), "userPresents": []any{}},
	}
	c := serveHome(t, &fakeHome{ownID: "100000000000001", resp: resp})

	got, err := c.HomeRefresh(context.Background(), RefreshWebPayments)
	if err != nil {
		t.Fatalf("HomeRefresh: %v", err)
	}
	res := got.UpdatedResources
	if res.UserPresents == nil {
		t.Error("UserPresents = nil, want an empty slice for a key sent empty")
	}
	if res.UserHonorMissions != nil || res.UserGamedata != nil || got.UserLoginBonuses != nil {
		t.Errorf("absent keys decoded non-nil: honorMissions=%v gamedata=%v loginBonuses=%v",
			res.UserHonorMissions, res.UserGamedata, got.UserLoginBonuses)
	}
}

func TestHomeRefreshNotConfigured(t *testing.T) {
	cfg := testConfig()
	cfg.Credential = ""

	if _, err := New(cfg, nil).HomeRefresh(context.Background()); err != ErrNotConfigured {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
