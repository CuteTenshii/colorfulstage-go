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

// clientStartLiveBody is an encrypted live-start body captured from the real game client: song 82, difficulty 407,
// vocal 74, deck 1, three boosts, no auto-play, still background.
const clientStartLiveBody = "783f8c56d2d3c16507f8b3b4a3814c8d16c959cae8e198e0f5e47a255501d33c" +
	"e08835c5bc450fe1b08d282230e787218e80286f04a230b8490275de6004e65d" +
	"9b241780e071ca953bee7bae407e045f544aa71946d7fac4ecfde915bef7d8fe" +
	"54367e7083089d6b957f17bc7a2fa2bb"

// clientFinishLiveBody is the encrypted result body the real game client sent to finish the sampled play: score
// 115200, 236 perfect, 61 great, 18 good, 4 bad, 22 miss, combo 78, life 0, tap count 227, no mirror.
const clientFinishLiveBody = "12bb7607784d8a5a0503fd2804dc0daae4d8dff447b472b5f3d654635e1d7f80" +
	"edec7e6022f51b12693aadc6a0514bbe61e3e2d166a4f158deb43f15769d98b7" +
	"705ad9355981008cc6115953afe545dab0a3210260c7c2a9b457685be27d0bfc" +
	"829747b448525e3b8cfdb971117931c50d16e06f03d6dd84f08598078b52d210" +
	"18d82411d1623aa3850ae6dc2d157202dbc417319d5dce9ecf71245a574afe21" +
	"7c6331fa830de2350cdf77a696047625cf2c220abf029c6b3b85771dac7e6658" +
	"2ae3529de8b5fac3b9f52fbcb3f305c7"

// sampleResult is the sampled play's result: the counts the captured client body above submits.
func sampleResult() FinishLiveRequest {
	return FinishLiveRequest{
		Score: 115200, PerfectCount: 236, GreatCount: 61, GoodCount: 18, BadCount: 4, MissCount: 22,
		MaxCombo: 78, Life: 0, TapCount: 227, MusicCategoryName: "image",
		IngameCutinCharacterArchiveVoiceGroupIDs: []int{2010070, 2210011, 2040066, 2210021},
	}
}

func TestStartLiveSendsClientBodyAndDecodes(t *testing.T) {
	var gotPath, gotToken string
	var gotBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("POST /user/{id}/live", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = raw
		reply(t, w, map[string]any{
			"userLiveId":  "live-1",
			"skills":      []map[string]any{{"seq": 1, "cardId": 82}, {"seq": 2, "cardId": 1}},
			"comboCutins": []map[string]any{{"cardId1": 1, "cardId2": 82, "ingameCutinCharacterId": 222}},
			"updatedResources": map[string]any{
				"now":       int64(1795995540687),
				"userBoost": map[string]any{"current": 33, "recoveryAt": int64(1795995681041)},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.StartLive(context.Background(), StartLiveRequest{
		MusicID: 82, MusicDifficultyID: 407, MusicVocalID: 74, DeckID: 1, BoostCount: 3, MusicCategoryName: "image",
	})
	if err != nil {
		t.Fatalf("StartLive: %v", err)
	}
	if gotPath != "/user/100000000000001/live" {
		t.Errorf("path = %q, want the signed-in account's id", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if want := mustDecodeHex(t, clientStartLiveBody); !bytes.Equal(gotBody, want) {
		t.Errorf("body = %x, want the captured client body %x", gotBody, want)
	}
	want := StartLiveResponse{
		UserLiveID:  "live-1",
		Skills:      []LiveSkill{{Seq: 1, CardID: 82}, {Seq: 2, CardID: 1}},
		ComboCutins: []LiveComboCutin{{CardID1: 1, CardID2: 82, IngameCutinCharacterID: 222}},
		UpdatedResources: HomeUpdatedResources{
			Now:       1795995540687,
			UserBoost: &UserBoost{Current: 33, RecoveryAt: 1795995681041},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestStartLiveNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.StartLive(context.Background(), StartLiveRequest{MusicID: 1}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}

func TestFinishLiveSendsClientBodyAndDecodes(t *testing.T) {
	var gotPath, gotToken string
	var gotBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("PUT /user/{id}/live/{live}", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = raw
		reply(t, w, map[string]any{
			"scoreRank": "rank_c", "score": 115200, "maxCombo": 78,
			"updatedResources": map[string]any{"now": int64(1795995681041)},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.FinishLive(context.Background(), "live-1", sampleResult())
	if err != nil {
		t.Fatalf("FinishLive: %v", err)
	}
	if gotPath != "/user/100000000000001/live/live-1" {
		t.Errorf("path = %q, want the live under the signed-in account's id", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if want := mustDecodeHex(t, clientFinishLiveBody); !bytes.Equal(gotBody, want) {
		t.Errorf("body = %x, want the captured client body %x", gotBody, want)
	}
	want := FinishLiveResponse{
		ScoreRank: "rank_c", Score: 115200, MaxCombo: 78,
		UpdatedResources: HomeUpdatedResources{Now: 1795995681041},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestFinishLiveNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.FinishLive(context.Background(), "live-1", sampleResult()); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}

// The fixture and want values are the captured sample play's response, trimmed: the counts and rewards are real, the
// big updatedResources sections keep one real entry each.
func TestFinishLiveResponseDecodesServerShape(t *testing.T) {
	exp := map[string]any{
		"beforeTotalExp": 42000, "afterTotalExp": 45000, "beforeExp": 6980, "afterExp": 9980,
		"beforeLevel": 6, "afterLevel": 6,
	}
	cardExp := map[string]any{
		"beforeTotalExp": 126000, "afterTotalExp": 135000, "beforeExp": 2000, "afterExp": 0,
		"beforeLevel": 18, "afterLevel": 19,
	}
	emptyExp := map[string]any{
		"beforeTotalExp": 0, "afterTotalExp": 0, "beforeExp": 0, "afterExp": 0,
		"beforeLevel": 1, "afterLevel": 1,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("PUT /user/{id}/live/{live}", func(w http.ResponseWriter, _ *http.Request) {
		// Raw maps, so the coin reward really omits resourceId and the empty arrays are really sent empty.
		reply(t, w, map[string]any{
			"scoreRank": "rank_c", "score": 115200,
			"perfectCount": 236, "greatCount": 61, "goodCount": 18, "badCount": 4, "missCount": 22,
			"maxCombo":     78,
			"highScoreFlg": true, "fullComboFlg": false, "fullPerfectFlg": false,
			"userExpResult": exp,
			"deckCardExpResults": []map[string]any{
				{"index": 1, "expResult": cardExp}, {"index": 2, "expResult": cardExp},
			},
			"unitExpResults": []any{},
			"userDeck": map[string]any{
				"userId": int64(100000000000001), "deckId": 1, "name": "Group 01", "leader": 82, "subLeader": 1,
				"member1": 82, "member2": 1, "member3": 5, "member4": 9, "member5": 13,
			},
			"boost": map[string]any{
				"id": 4, "costBoost": 3, "isEventOnly": false, "expRate": 15, "rewardRate": 15,
				"livePointRate": 15, "eventPointRate": 15, "bondsExpRate": 15,
			},
			"bondsUpdateExpResults": []map[string]any{
				{"bondsGroupId": 10121, "expResult": emptyExp, "grantedBondsRewards": []any{}},
			},
			"userLivePoint": map[string]any{
				"addNormalProgress": 15, "addDailyBonusProgress": 0, "livePointBonusRemaining": 3,
				"liveMissionPeriodId": 64,
			},
			"scoreRankRewards": []map[string]any{
				{"resourceType": "coin", "quantity": 2250},
				{"resourceType": "practice_ticket", "resourceId": 1, "quantity": 30},
				{"resourceType": "material", "resourceId": 4, "quantity": 30},
			},
			"userMusicAchievements":           []any{},
			"limitedTermScoreRankRewards":     []any{},
			"playerRankRewards":               []any{},
			"musicAchievementRewards":         []any{},
			"isPreliminaryTournament":         false,
			"isEventMaintenance":              false,
			"userEventDeviceTransferRestrict": map[string]any{"isRestrictDeviceTransfer": false},
			"updatedResources": map[string]any{
				"now":       int64(1795995681041),
				"userBoost": map[string]any{"current": 30, "recoveryAt": int64(1795995681041)},
				"userMusicResults": []map[string]any{{
					"musicId": 82, "musicDifficultyType": "normal", "playType": "solo", "playResult": "clear",
					"highScore": 115200,
				}},
				"userEventMissions": []map[string]any{{
					"eventId": 187, "eventMissionCategory": "daily", "eventMissionType": "live_bonus",
					"progress": 3, "updatedAt": int64(1795995681041), "achievedMissionIds": []any{},
				}},
				"userLiveMissions": []map[string]any{{
					"liveMissionPeriodId": 64, "liveMissionStatus": "free", "progress": 150, "paidProgress": 0,
					"achievedMissionIds": []any{},
				}},
			},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.FinishLive(context.Background(), "live-1", sampleResult())
	if err != nil {
		t.Fatalf("FinishLive: %v", err)
	}
	expResult := ExpResult{
		BeforeTotalExp: 42000, AfterTotalExp: 45000, BeforeExp: 6980, AfterExp: 9980, BeforeLevel: 6, AfterLevel: 6,
	}
	cardExpResult := ExpResult{
		BeforeTotalExp: 126000, AfterTotalExp: 135000, BeforeExp: 2000, AfterExp: 0, BeforeLevel: 18, AfterLevel: 19,
	}
	practiceTicketID, materialID := 1, 4
	want := FinishLiveResponse{
		ScoreRank: "rank_c", Score: 115200,
		PerfectCount: 236, GreatCount: 61, GoodCount: 18, BadCount: 4, MissCount: 22, MaxCombo: 78,
		HighScoreFlg:   true,
		FullComboFlg:   false,
		FullPerfectFlg: false,
		UserExpResult:  expResult,
		DeckCardExpResults: []DeckCardExpResult{
			{Index: 1, ExpResult: cardExpResult}, {Index: 2, ExpResult: cardExpResult},
		},
		BondsUpdateExpResults: []BondsExpResult{{
			BondsGroupID:        10121,
			ExpResult:           ExpResult{BeforeLevel: 1, AfterLevel: 1},
			GrantedBondsRewards: []map[string]any{},
		}},
		UnitExpResults: []map[string]any{},
		UserDeck: UserDeck{
			UserID: 100000000000001, DeckID: 1, Name: "Group 01", Leader: 82, SubLeader: 1,
			Member1: 82, Member2: 1, Member3: 5, Member4: 9, Member5: 13,
		},
		Boost: &LiveBoost{
			ID: 4, CostBoost: 3, IsEventOnly: false, ExpRate: 15, RewardRate: 15, LivePointRate: 15,
			EventPointRate: 15, BondsExpRate: 15,
		},
		UserLivePoint: &UserLivePoint{
			AddNormalProgress: 15, AddDailyBonusProgress: 0, LivePointBonusRemaining: 3, LiveMissionPeriodID: 64,
		},
		ScoreRankRewards: []LiveReward{
			{ResourceType: "coin", Quantity: 2250},
			{ResourceType: "practice_ticket", ResourceID: &practiceTicketID, Quantity: 30},
			{ResourceType: "material", ResourceID: &materialID, Quantity: 30},
		},
		UserMusicAchievements:           []map[string]any{},
		LimitedTermScoreRankRewards:     []map[string]any{},
		PlayerRankRewards:               []map[string]any{},
		MusicAchievementRewards:         []map[string]any{},
		IsPreliminaryTournament:         false,
		IsEventMaintenance:              false,
		UserEventDeviceTransferRestrict: &UserEventDeviceTransferRestrict{},
		UpdatedResources: HomeUpdatedResources{
			Now:       1795995681041,
			UserBoost: &UserBoost{Current: 30, RecoveryAt: 1795995681041},
			UserMusicResults: []UserMusicResult{{
				MusicID: 82, MusicDifficultyType: "normal", PlayType: "solo", PlayResult: "clear", HighScore: 115200,
			}},
			UserEventMissions: []UserEventMission{{
				EventID: 187, EventMissionCategory: "daily", EventMissionType: "live_bonus", Progress: 3,
				UpdatedAt: 1795995681041, AchievedMissionIDs: []any{},
			}},
			UserLiveMissions: []UserLiveMission{{
				LiveMissionPeriodID: 64, LiveMissionStatus: "free", Progress: 150, PaidProgress: 0,
				AchievedMissionIDs: []any{},
			}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

// clientLiveResultVoiceBody is the encrypted body the real game client sent after the sampled play's result,
// unlocking results-screen voice 3030012.
const clientLiveResultVoiceBody = "17d4302a5565c73ecb0bb3a95d98a139d67c8d4c8d1c3c1a5a875c69e86f8779" +
	"a7ca2ba7fa1a7c963b6f01484a1f472ce9ce17b896a84a5324251ee80abfcc7b" +
	"71ff69842a5cf57883bbcfb7dcb98b12df53f0352d82fd12f35dc80c2aaf365c" +
	"267ab8623c890e2477e07feea4370699"

func TestUnlockLiveResultVoiceSendsClientBodyAndDecodes(t *testing.T) {
	var gotPath, gotToken string
	var gotBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	route := "POST /user/{id}/live-character-archive-voice/live-result"
	mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = raw
		reply(t, w, map[string]any{"updatedResources": map[string]any{
			"userLiveCharacterArchiveVoice": map[string]any{"characterArchiveVoiceGroupIds": []int{3030001, 3030012}},
		}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.UnlockLiveResultVoice(context.Background(), "f8a12dee-f81f-4064-b0ca-effa7fe9e75a", 3030012)
	if err != nil {
		t.Fatalf("UnlockLiveResultVoice: %v", err)
	}
	if gotPath != "/user/100000000000001/live-character-archive-voice/live-result" {
		t.Errorf("path = %q, want the route under the signed-in account", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if want := mustDecodeHex(t, clientLiveResultVoiceBody); !bytes.Equal(gotBody, want) {
		t.Errorf("body = %x, want the captured client body %x", gotBody, want)
	}
	want := LiveResultVoiceResponse{UpdatedResources: HomeUpdatedResources{
		UserLiveCharacterArchiveVoice: &UserLiveCharacterArchiveVoice{CharacterArchiveVoiceGroupIDs: []int{3030001, 3030012}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestUnlockLiveResultVoiceNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.UnlockLiveResultVoice(context.Background(), "live-1", 3030012); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
