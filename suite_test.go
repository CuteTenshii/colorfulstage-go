package colorfulstage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/carlmjohnson/requests"
)

func intptr(n int) *int { return &n }

func int64ptr(n int64) *int64 { return &n }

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

func TestGetSuiteRequestsOwnAccountAndDecodes(t *testing.T) {
	want := SuiteResponse{
		Now: 1795906570643,
		UserGamedata: &UserGamedata{
			UserID: 100000000000001, Name: "Miku", Rank: 12, Exp: 30, TotalExp: 900,
			Coin: 5000, VirtualCoin: 20, Deck: 1, LastLoginAt: 1795884220050,
		},
		UserProfile: &UserProfile{UserID: 100000000000001, ProfileImageType: "leader"},
		UserConfig: &SuiteUserConfig{
			FriendRequestScope: "all", DefaultMusicType: "sekai", IsDisplayLoginStatus: true,
			NaOptoutAdvertisingType: "on", NaOptoutSupportAndAnalyticsType: "off",
		},
		UserChargedCurrency: &UserChargedCurrency{
			Free: 300, Paid: 120, PaidUnitPrices: []map[string]any{{"price": "1.99"}},
		},
		UserTutorial: &UserTutorial{TutorialStatus: "start"},
		UserCards: []SuiteUserCard{{
			UserID: 100000000000001, CardID: 81, Level: 20, Exp: 10, TotalExp: 400, SkillLevel: 2, SkillExp: 5,
			TotalSkillExp: 50, MasterRank: 1, DuplicateCount: 1, DefaultImage: "original",
			SpecialTrainingStatus: "not_doing", CreatedAt: 1795882959675,
			Episodes: []UserCardEpisode{
				{CardEpisodeID: 161, ScenarioStatus: "unreleased"},
				{
					CardEpisodeID: 162, ScenarioStatus: "can_not_read", IsNotSkipped: true,
					ScenarioStatusReasons: []string{"unread_before_scenario", "not_enough_release_condition"},
				},
			},
		}},
		UserDecks: []UserDeck{{
			UserID: 100000000000001, DeckID: 1, Name: "Team 1", Leader: 81, SubLeader: 89,
			Member1: 81, Member2: 89, Member3: 93, Member4: 97, Member5: 101,
		}},
		UserCharacters: []SuiteUserCharacter{{CharacterID: 1, CharacterRank: 3, Exp: 7, TotalExp: 70}},
		UserUnits:      []UserUnit{{UserID: 100000000000001, Unit: "idol", Rank: 2, Exp: 4, TotalExp: 40}},
		UserAreas: []UserArea{
			{AreaID: 1, UserAreaStatus: UserAreaStatus{AreaID: 1, Status: "released"}},
			{
				AreaID: 5,
				UserAreaStatus: UserAreaStatus{
					AreaID: 5, Status: "released",
					UserAreaPlaylistStatus: &UserAreaPlaylistStatus{AreaPlaylistID: 1, Status: "unreleased"},
				},
				AreaItems: []map[string]any{{"areaItemId": int8(3)}},
			},
		},
		UserMusics:      []UserMusic{{MusicID: 1}, {MusicID: 310}},
		UserMusicVocals: []UserMusicVocal{{MusicID: 1, MusicVocalID: 1}},
		UserPresents: []UserPresent{
			{
				PresentID: "02b5e883-47ca-49fa-8877-bae0979c080e", Seq: 9223370240971816132, ResourceType: "music",
				ResourceID: intptr(310), ResourceQuantity: 1, Reason: "Gift of event song", GrantedAt: 1795882959675,
			},
			{
				PresentID: "a1", Seq: 2, ResourceType: "jewel", ResourceQuantity: 100, Reason: "Login bonus",
				GrantedAt: 1795882959675, ExpiredAt: int64ptr(1798476066031),
			},
			{
				PresentID: "a2", Seq: 3, ResourceType: "card", ResourceID: intptr(81), ResourceLevel: intptr(1),
				ResourceQuantity: 1, Reason: "Gift", GrantedAt: 1795882959675, ExpiredAt: int64ptr(1798476066031),
			},
		},
	}
	var paths []string
	c := serveSuite(t, "100000000000001", want, &paths)

	got, err := c.GetSuite(context.Background())
	if err != nil {
		t.Fatalf("GetSuite: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("suite = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(paths, []string{"/suite/user/100000000000001"}) {
		t.Errorf("suite paths = %q, want the signed-in user's id once", paths)
	}
}

func TestGetSuiteForbidden(t *testing.T) {
	var paths []string
	c := serveSuite(t, "100000000000002", SuiteResponse{}, &paths)

	_, err := c.GetSuite(context.Background())
	if !requests.HasStatusErr(err, http.StatusForbidden) {
		t.Errorf("err = %v, want a 403 status error", err)
	}
	if len(paths) != 2 {
		t.Errorf("suite requests = %d, want 2 (one retry after re-auth)", len(paths))
	}
}

func TestGetSuiteNotConfigured(t *testing.T) {
	cfg := testConfig()
	cfg.DeviceID = ""
	c := New(cfg, nil)

	if _, err := c.GetSuite(context.Background()); err != ErrNotConfigured {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}

func TestGetSuitePartialSendsNamesAndDecodes(t *testing.T) {
	want := SuiteResponse{
		Now:                 1795906570643,
		UserRankMatchResult: &UserRankMatchResult{LiveStatus: "none"},
		UserViewableAppeal:  &UserViewableAppeal{AppealIDs: []int{1}},
		UserGamedata:        &UserGamedata{UserID: 100000000000001, Name: "Miku", Rank: 12},
		UserSubscriptions:   []map[string]any{},
	}
	var paths []string
	c := serveSuite(t, "100000000000001", want, &paths)

	got, err := c.GetSuite(context.Background(), SuiteKeyUserGamedata, SuiteKeyUserSubscriptions)
	if err != nil {
		t.Fatalf("GetSuite: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("suite = %+v, want %+v", got, want)
	}
	wantURI := "/suite/user/100000000000001?isForceAllReload=false&name=user_gamedata&name=user_subscription"
	if !reflect.DeepEqual(paths, []string{wantURI}) {
		t.Errorf("suite requests = %q, want %q", paths, wantURI)
	}
}

// A partial read leaves out the sections not requested; they must decode as nil, not as zero values.
func TestGetSuitePartialLeavesUnrequestedNil(t *testing.T) {
	var paths []string
	c := serveSuite(t, "100000000000001", map[string]any{"now": int64(1), "userCards": []any{}}, &paths)

	got, err := c.GetSuite(context.Background(), SuiteKeyUserCards)
	if err != nil {
		t.Fatalf("GetSuite: %v", err)
	}
	if got.UserGamedata != nil || got.UserProfile != nil || got.UserConfig != nil || got.UserTutorial != nil {
		t.Errorf("unrequested sections decoded non-nil: %+v", got)
	}
	if got.UserCards == nil {
		t.Error("UserCards = nil, want an empty slice for a section sent empty")
	}
}

func TestGetSuiteDecodesFriends(t *testing.T) {
	want := SuiteResponse{UserFriends: []UserFriend{{
		OpponentUserID:   762680269273919490,
		FriendStatus:     "pending_request",
		Message:          "Hi there! Nice to meet you!",
		RequestExpiredAt: 1796511792260,
		UserLoginStatus:  UserLoginStatus{LoginStatus: "offline"},
		OpponentUserFriendProfile: UserFriendProfile{
			Name: "10shii",
			UserProfile: UserProfile{
				UserID: 762680269273919490, Word: strptr(""), TwitterID: strptr(""), ProfileImageType: "leader",
			},
			UserCard: UserCard{
				CardID: 82, Level: 18, DefaultImage: "original", SpecialTrainingStatus: "not_doing",
			},
			UserProfileHonors: []UserProfileHonor{},
			UserHonorMissions: []map[string]any{},
			UserPlayerFrames:  []map[string]any{},
		},
	}}}
	var paths []string
	c := serveSuite(t, "100000000000001", want, &paths)

	got, err := c.GetSuite(context.Background(), SuiteKeyUserFriends)
	if err != nil {
		t.Fatalf("GetSuite: %v", err)
	}
	if !reflect.DeepEqual(got.UserFriends, want.UserFriends) {
		t.Errorf("friends = %+v, want %+v", got.UserFriends, want.UserFriends)
	}
	if wantURI := "/suite/user/100000000000001?isForceAllReload=false&name=user_friend"; paths[0] != wantURI {
		t.Errorf("request = %q, want %q", paths[0], wantURI)
	}
}
