package colorfulstage

// userAPIRequest is the body of POST user, the unauthenticated call that creates a new account.
type userAPIRequest struct {
	Platform        string `msgpack:"platform"`
	DeviceModel     string `msgpack:"deviceModel"`
	OperatingSystem string `msgpack:"operatingSystem"`
}

// userAPIResponse is the part of the registration response that provisions the account: the user id and credential.
type userAPIResponse struct {
	UserRegistration userRegistration `msgpack:"userRegistration"`
	Credential       string           `msgpack:"credential"`
}

type userRegistration struct {
	UserID int64 `msgpack:"userId"`
}

// userAuthRequest is the body of PUT user/{id}/auth. Field keys match the game client's MessagePack contract.
type userAuthRequest struct {
	Credential string `msgpack:"credential"`
	DeviceID   string `msgpack:"deviceId"`
	Trigger    string `msgpack:"authTriggerType"`
}

// userAuthResponse is the part of the auth response the client reads: the session token and the live asset/data
// versions the server expects on later calls.
type userAuthResponse struct {
	SessionToken string `msgpack:"sessionToken"`
	AssetVersion string `msgpack:"assetVersion"`
	DataVersion  string `msgpack:"dataVersion"`
}

// homeRefreshRequest is the body of PUT user/{selfId}/home/refresh.
type homeRefreshRequest struct {
	RefreshableTypes []RefreshableType `msgpack:"refreshableTypes"`
	IsAdult          bool              `msgpack:"isAdult"`
}

// integrityClaims is the payload of the integrity-report JWT: the client's anti-cheat checks. The field order is the
// client's, so the signed token matches a real report.
type integrityClaims struct {
	Certificate          *string `json:"certificate"`
	JailBreakFlg         bool    `json:"jailBreakFlg"`
	GameGuardianFlg      bool    `json:"gameGuardianFlg"`
	DebugAttachFlg       bool    `json:"debugAttachFlg"`
	OverlayPermissionFlg bool    `json:"overlayPermissionFlg"`
	EmulatorFlg          bool    `json:"emulatorFlg"`
	RootFlg              bool    `json:"rootFlg"`
	DynamicLibrary       any     `json:"dynamicLibrary"`
}

// integrityReportRequest is the body of POST user/{selfId}/{integrityReportPath}: the signed integrityClaims.
type integrityReportRequest struct {
	Param string `msgpack:"param"`
}

// emptyRequest encrypts to an empty plaintext, the body the game client sends on calls that carry no fields.
type emptyRequest struct{}

// MarshalMsgpack encodes nothing, not even an empty map, so the body is one block of padding.
func (emptyRequest) MarshalMsgpack() ([]byte, error) { return nil, nil }

// liveTypeSolo is the liveType of a solo live, the only value observed.
const liveTypeSolo = "solo"

// liveResultVoiceRequest is the body of POST user/{selfId}/live-character-archive-voice/live-result, in the order the
// client sends it.
type liveResultVoiceRequest struct {
	VoiceGroupID int    `msgpack:"liveResultCharacterArchiveVoiceGroupId"`
	LiveType     string `msgpack:"liveType"`
	UserLiveID   string `msgpack:"userLiveId"`
}

// claimPresentsRequest is the body of POST user/{selfId}/present.
type claimPresentsRequest struct {
	PresentIDs []string `msgpack:"presentIds"`
}

// UserProfileResponse is the game's GET user/{self}/{target}/profile response: the trimmed public view of another
// player (one shown UserDeck, no music/area/gamedata). Every field is decoded; UserHonorMissions and each custom
// card's canvas stay raw maps (shape unobserved / too variable), and fields the server omits when unset are pointers.
type UserProfileResponse struct {
	User                          User                            `msgpack:"user"`
	UserProfile                   UserProfile                     `msgpack:"userProfile"`
	TotalPower                    TotalPower                      `msgpack:"totalPower"`
	UserDeck                      UserDeck                        `msgpack:"userDeck"`
	UserCards                     []UserCard                      `msgpack:"userCards"`
	UserCharacters                []UserCharacter                 `msgpack:"userCharacters"`
	UserMusicDifficultyClearCount []UserMusicDifficultyClearCount `msgpack:"userMusicDifficultyClearCount"`
	UserMultiLiveTopScoreCount    UserMultiLiveTopScoreCount      `msgpack:"userMultiLiveTopScoreCount"`
	UserChallengeLiveSoloStages   []UserChallengeLiveSoloStage    `msgpack:"userChallengeLiveSoloStages"`
	UserChallengeLiveSoloResult   *UserChallengeLiveSoloResult    `msgpack:"userChallengeLiveSoloResult"`
	UserHonors                    []UserHonor                     `msgpack:"userHonors"`
	UserBondsHonors               []UserBondsHonor                `msgpack:"userBondsHonors"`
	UserProfileHonors             []UserProfileHonor              `msgpack:"userProfileHonors"`
	UserStoryFavorites            []UserStoryFavorite             `msgpack:"userStoryFavorites"`
	UserCustomProfileCards        []UserCustomProfileCard         `msgpack:"userCustomProfileCards"`
	UserConfig                    UserConfig                      `msgpack:"userConfig"`
	IsMysekaiOwnerAcceptVisit     bool                            `msgpack:"isMysekaiOwnerAcceptVisit"`

	// UserHonorMissions was empty for every sampled account, so its element shape is unverified; kept as raw maps.
	UserHonorMissions []map[string]any `msgpack:"userHonorMissions"`
}

// User is the player's public identity.
type User struct {
	UserID int64  `msgpack:"userId"`
	Name   string `msgpack:"name"`
	Rank   int    `msgpack:"rank"` // account level, not a leaderboard position
}

// UserProfile is the player's editable public profile. Word is the comment shown under the name and TwitterID the
// linked handle; the server omits both keys when the player has not set them, so they are pointers (nil when unset,
// distinct from an empty string). ProfileImageType is "leader" or a character image.
type UserProfile struct {
	UserID           int64   `msgpack:"userId"`
	Word             *string `msgpack:"word"`
	TwitterID        *string `msgpack:"twitterId"`
	ProfileImageType string  `msgpack:"profileImageType"`
}

// TotalPower is the player's team power with the game's full bonus breakdown; TotalPower is the headline sum.
type TotalPower struct {
	TotalPower                                  int `msgpack:"totalPower"`
	BasicCardTotalPower                         int `msgpack:"basicCardTotalPower"` // pre-bonus deck power
	CharacterRankBonus                          int `msgpack:"characterRankBonus"`
	HonorBonus                                  int `msgpack:"honorBonus"`
	AreaItemBonus                               int `msgpack:"areaItemBonus"`
	MysekaiGateLevelBonus                       int `msgpack:"mysekaiGateLevelBonus"`
	MysekaiFixtureGameCharacterPerformanceBonus int `msgpack:"mysekaiFixtureGameCharacterPerformanceBonus"`
}

// UserDeck is the team the player shows on their profile. The leader, sub-leader and member fields hold card ids.
type UserDeck struct {
	UserID    int64  `msgpack:"userId"`
	DeckID    int    `msgpack:"deckId"`
	Name      string `msgpack:"name"`
	Leader    int    `msgpack:"leader"`    // card id in the leader slot
	SubLeader int    `msgpack:"subLeader"` // card id in the sub-leader slot
	Member1   int    `msgpack:"member1"`   // card ids of the five team slots
	Member2   int    `msgpack:"member2"`
	Member3   int    `msgpack:"member3"`
	Member4   int    `msgpack:"member4"`
	Member5   int    `msgpack:"member5"`
}

// Members returns the card ids of the five team slots in slot order. An empty slot is 0, so positions stay aligned
// with the in-game team.
func (d UserDeck) Members() []int {
	return []int{d.Member1, d.Member2, d.Member3, d.Member4, d.Member5}
}

// UserCard is one card the player owns, as shown on the profile. DefaultImage is "original" or "special_training";
// SpecialTrainingStatus is "not_doing" or "done".
type UserCard struct {
	CardID                int    `msgpack:"cardId"`
	Level                 int    `msgpack:"level"`
	MasterRank            int    `msgpack:"masterRank"` // 0-5, raised by collecting duplicate copies
	DefaultImage          string `msgpack:"defaultImage"`
	SpecialTrainingStatus string `msgpack:"specialTrainingStatus"`
}

// UserCharacter is a character's rank (the character-specific progression level).
type UserCharacter struct {
	CharacterID   int `msgpack:"characterId"`
	CharacterRank int `msgpack:"characterRank"`
}

// UserMusicDifficultyClearCount is the player's clear totals for one difficulty. MusicDifficultyType is one of
// "easy", "normal", "hard", "expert", "master", "append".
type UserMusicDifficultyClearCount struct {
	MusicDifficultyType string `msgpack:"musicDifficultyType"`
	LiveClear           int    `msgpack:"liveClear"`  // number of songs cleared at this difficulty
	FullCombo           int    `msgpack:"fullCombo"`  // of those, how many full-comboed
	AllPerfect          int    `msgpack:"allPerfect"` // of those, how many all-perfected
}

// UserMultiLiveTopScoreCount is how many multiplayer lives the player finished as MVP or Super Star.
type UserMultiLiveTopScoreCount struct {
	MVP       int `msgpack:"mvp"`
	SuperStar int `msgpack:"superStar"`
}

// UserProfileHonor is a title badge the player displays. Seq is the display slot; for a bonds honor BondsHonorWordID
// and BondsHonorViewType select its wording and layout (BondsHonorViewType is "none" for an ordinary honor). Fields
// follow the game client's UserProfileHonor type.
type UserProfileHonor struct {
	Seq                int    `msgpack:"seq"`
	ProfileHonorType   string `msgpack:"profileHonorType"`
	HonorID            int    `msgpack:"honorId"`
	HonorLevel         int    `msgpack:"honorLevel"`
	BondsHonorWordID   int    `msgpack:"bondsHonorWordId"`
	BondsHonorViewType string `msgpack:"bondsHonorViewType"`
}

// UserConfig is the slice of the player's settings exposed on the profile; FriendRequestScope is "all", "friend",
// or "none".
type UserConfig struct {
	FriendRequestScope string `msgpack:"friendRequestScope"`
}

// UserHonor is a title the player has earned, as held in their collection. Level is its tier.
type UserHonor struct {
	HonorID int `msgpack:"honorId"`
	Level   int `msgpack:"level"`
}

// UserBondsHonor is a bonds title (earned from a character pair's bond), as held in their collection.
type UserBondsHonor struct {
	BondsHonorID int `msgpack:"bondsHonorId"`
	Level        int `msgpack:"level"`
}

// UserChallengeLiveSoloStage is one cleared challenge-live stage: there is an entry per stage the player has cleared,
// so a character appears once for each of its cleared Rank levels.
type UserChallengeLiveSoloStage struct {
	CharacterID int `msgpack:"characterId"`
	Rank        int `msgpack:"rank"` // stage rank (tier) cleared, counting up from 1
}

// UserChallengeLiveSoloResult is the player's best challenge-live run: the character played and the high score. The
// server omits it for a player who has never set one, so it is a pointer in the response.
type UserChallengeLiveSoloResult struct {
	CharacterID int `msgpack:"characterId"`
	HighScore   int `msgpack:"highScore"`
}

// UserStoryFavorite is a story the player has pinned to their profile with a comment. ShareNo is the display slot;
// StoryType is e.g. "event_story"; IsSpoiler hides the comment behind a spoiler warning.
type UserStoryFavorite struct {
	ShareNo   int    `msgpack:"shareNo"`
	StoryType string `msgpack:"storyType"`
	StoryID   int    `msgpack:"storyId"`
	Comment   string `msgpack:"comment"`
	IsSpoiler bool   `msgpack:"isSpoiler"`
}

// UserCustomProfileCard is one of the player's custom profile cards. CustomProfileCard is the card's full canvas
// layout (members, shapes, decals, texts and so on); it is a deep, highly variable editor payload, so it is kept as
// a raw map to decode every field without a brittle schema. The surrounding ids and Seq (display slot) are typed.
type UserCustomProfileCard struct {
	CustomProfileCardID int            `msgpack:"customProfileCardId"`
	CustomProfileID     int            `msgpack:"customProfileId"`
	Seq                 int            `msgpack:"seq"`
	CustomProfileCard   map[string]any `msgpack:"customProfileCard"`
}

// SystemResponse is the game's GET system response: the server's maintenance state and every app build it knows,
// each with the asset version that build loads. It needs no sign-in.
type SystemResponse struct {
	AppVersions       []AppVersion `msgpack:"appVersions"`
	MaintenanceStatus string       `msgpack:"maintenanceStatus"` // "maintenance_out" when the servers are up
	Profile           string       `msgpack:"profile"`           // server environment, e.g. "production"
	ServerDate        int64        `msgpack:"serverDate"`        // server clock, epoch milliseconds
	Timezone          string       `msgpack:"timezone"`
}

// AppVersion is one app build the server recognizes. AppVersionStatus is "available" or "not_available" (the build is
// forced to update); AssetVersion is the asset set that build loads.
type AppVersion struct {
	AppVersion       string `msgpack:"appVersion"`
	AppVersionStatus string `msgpack:"appVersionStatus"`
	AssetVersion     string `msgpack:"assetVersion"`
	MultiPlayVersion string `msgpack:"multiPlayVersion"`
	SystemProfile    string `msgpack:"systemProfile"`
}

// InvitationResponse is the game's GET user/{self}/invitation response: the account's friend-invitation (referral)
// records.
type InvitationResponse struct {
	// UserInvitations was empty for every sampled account, so its element shape is unverified; kept as raw maps.
	// TODO: replace with a typed UserInvitation struct once an account with invitation history is sampled.
	UserInvitations []map[string]any `msgpack:"userInvitations"`
}

// AgeInfoResponse is the game's GET user/na/{self}/legal/ageinfo response: the birth date the account entered. The
// date fields are nil for an account that never entered one, which gets only its user id back.
type AgeInfoResponse struct {
	UserID       int64 `msgpack:"userId"`
	YearOfBirth  *int  `msgpack:"yearOfBirth"`
	MonthOfBirth *int  `msgpack:"monthOfBirth"` // 1-12
	DayOfBirth   *int  `msgpack:"dayOfBirth"`
	Age          *int  `msgpack:"age"` // in whole years, as the server computes it now
}

// startAdRewardRequest is the body of POST user/{self}/ad-reward-gl/{id}. The client sends gameCharacterId as nil.
type startAdRewardRequest struct {
	GameCharacterID *int `msgpack:"gameCharacterId"`
}

// claimAdRewardRequest is the body of PUT user/{self}/ad-reward-gl/{id}.
type claimAdRewardRequest struct {
	ShopItemID int `msgpack:"shopItemId"`
}

// UserAdRewardGl is the account's state for one rewarded ad. DailyCount is how many times it was claimed today;
// LastRewardedAt is nil until the first claim. Times are epoch milliseconds.
type UserAdRewardGl struct {
	ID              int    `msgpack:"id"`
	LastPlayStartAt int64  `msgpack:"lastPlayStartAt"`
	LastRewardedAt  *int64 `msgpack:"lastRewardedAt"`
	DailyCount      int    `msgpack:"dailyCount"`
}

// ClaimAdRewardResponse is the game's PUT user/{selfId}/ad-reward-gl/{id} response: what the ad granted, and the
// account state it changed, such as the shop item now sold out and the song it unlocked.
type ClaimAdRewardResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
	ObtainedRewards  []LiveReward         `msgpack:"obtainedRewards"`
}

// UserShop is the account's view of one in-game shop: the state of each of its items.
type UserShop struct {
	ShopID        int            `msgpack:"shopId"`
	UserShopItems []UserShopItem `msgpack:"userShopItems"`
}

// UserShopItem is one shop item's state; Status is "sale" or "sold_out". Level is sent only for some items.
type UserShopItem struct {
	ShopItemID int    `msgpack:"shopItemId"`
	Status     string `msgpack:"status"`
	Level      *int   `msgpack:"level"`
}

// UserMissionStatus is one mission's state. MissionType is e.g. "beginner_mission_v2", "honor_mission",
// "live_mission", "panel_mission" or "weekly_mission_gl"; MissionStatus is "achieved" or "received".
type UserMissionStatus struct {
	MissionType   string `msgpack:"missionType"`
	MissionID     int    `msgpack:"missionId"`
	MissionStatus string `msgpack:"missionStatus"`
}

// ProfileHonor is one title to display, as sent to SetProfileHonors. It carries UserProfileHonor's fields in the
// order the game client sends them; an ordinary honor has ProfileHonorType "normal" and BondsHonorViewType "none".
type ProfileHonor struct {
	Seq                int    `msgpack:"seq"` // the display slot, from 1
	ProfileHonorType   string `msgpack:"profileHonorType"`
	HonorID            int    `msgpack:"honorId"`
	BondsHonorViewType string `msgpack:"bondsHonorViewType"`
	BondsHonorWordID   int    `msgpack:"bondsHonorWordId"`
	HonorLevel         int    `msgpack:"honorLevel"`
}

// profileHonorRequest is the body of PUT user/{self}/profile-honor.
type profileHonorRequest struct {
	ProfileHonors []ProfileHonor `msgpack:"profileHonors"`
}

// ProfileHonorResponse is the game's PUT user/{selfId}/profile-honor response: the account's base state.
type ProfileHonorResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// friendRequestRequest is the body of POST user/{self}/friend/{opponentId}, in the client's field order.
type friendRequestRequest struct {
	Message                   string `msgpack:"message"`
	FriendRequestSentLocation string `msgpack:"friendRequestSentLocation"`
}

// FriendResponse is the game's response to sending (POST) or cancelling (DELETE) a friend request at
// user/{selfId}/friend/{opponentId}: the account state it changed, whose UserFriends is the whole friend list after.
type FriendResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// blockRequest is the body of POST user/{self}/block/{opponentId}; the client repeats both ids in it.
type blockRequest struct {
	UserID         wireUserID `msgpack:"userId"`
	OpponentUserID wireUserID `msgpack:"opponentUserId"`
}

// BlockResponse is the game's response to blocking (POST) or unblocking (DELETE) user/{selfId}/block/{opponentId}:
// the account state it changed, whose UserBlocks is the whole block list after the change.
type BlockResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// UserBlock is one player the account blocked. BlockStatus was "standard_block" in the sample.
type UserBlock struct {
	OpponentUserID            int64             `msgpack:"opponentUserId"`
	BlockStatus               string            `msgpack:"blockStatus"`
	OpponentUserFriendProfile UserFriendProfile `msgpack:"opponentUserFriendProfile"`
}

// loginStatusRequest is the body of PUT user/{self}/login-status.
type loginStatusRequest struct {
	LoginStatus string `msgpack:"loginStatus"`
}

// ModuleMaintenanceResponse is the game's GET module-maintenance/{module} response: whether that one module is under
// maintenance.
type ModuleMaintenanceResponse struct {
	ModuleMaintenanceType string `msgpack:"moduleMaintenanceType"` // the module, lowercased, such as "billing_shop"
	IsOngoing             bool   `msgpack:"isOngoing"`
}

// InformationResponse is the game's GET information response: every in-game notice, past, current and scheduled.
// It needs no sign-in.
type InformationResponse struct {
	Informations []Information `msgpack:"informations"`
}

// Information is one in-game notice. Path is the notice page, relative to the game's web host for an "internal"
// BrowseType; StartAt/EndAt are epoch milliseconds and StartAt can lie in the future. EndAt is 0 for the few notices
// the home refresh sends with no end. BannerAssetbundleName is a pointer because the server omits it for notices
// without a banner.
type Information struct {
	ID                    int     `msgpack:"id"`
	Seq                   int     `msgpack:"seq"`
	DisplayOrder          int     `msgpack:"displayOrder"`
	Title                 string  `msgpack:"title"`
	Path                  string  `msgpack:"path"`
	InformationType       string  `msgpack:"informationType"` // "normal", "bug" or "content"
	InformationTag        string  `msgpack:"informationTag"`  // e.g. "information", "gacha", "music", "event"
	BrowseType            string  `msgpack:"browseType"`      // "internal" or "external"
	Platform              string  `msgpack:"platform"`        // "all" or one platform, e.g. "iOS"
	StartAt               int64   `msgpack:"startAt"`
	EndAt                 int64   `msgpack:"endAt"`
	BannerAssetbundleName *string `msgpack:"bannerAssetbundleName"`
}

// SuiteResponse is the game's GET suite/user/{selfId} response: the signed-in account's state. A full read carries
// about 160 user* keys; only those whose shape has been observed are decoded here, the rest are dropped (use Call to
// read them raw). A partial read carries the base set (Now through UserViewableAppeal) plus the keys requested, so
// every other field is nil there; a full read fills them all. UserSubscriptions was empty on the sampled account, so
// its element shape is unverified.
type SuiteResponse struct {
	Now                    int64                   `msgpack:"now"` // epoch milliseconds
	UserPresents           []UserPresent           `msgpack:"userPresents"`
	UserInformations       []Information           `msgpack:"userInformations"`
	UnreadUserTopics       []UserTopic             `msgpack:"unreadUserTopics"`
	UserHomeBanners        []UserHomeBanner        `msgpack:"userHomeBanners"`
	UserRecommendgls       []UserRecommendgl       `msgpack:"userRecommendgls"`
	UserGachaCeilExchanges []UserGachaCeilExchange `msgpack:"userGachaCeilExchanges"`
	UserMaterialExchanges  []UserMaterialExchange  `msgpack:"userMaterialExchanges"`
	//nolint:lll // the field mirrors the game's key, which alone nearly fills the line.
	UserHomeBillingShopDailyRandomItems []UserHomeBillingShopDailyRandomItem `msgpack:"userHomeBillingShopDailyRandomItems"`
	UserRankMatchResult                 *UserRankMatchResult                 `msgpack:"userRankMatchResult"`
	UserViewableAppeal                  *UserViewableAppeal                  `msgpack:"userViewableAppeal"`

	UserGamedata        *UserGamedata        `msgpack:"userGamedata"`
	UserProfile         *UserProfile         `msgpack:"userProfile"`
	UserConfig          *SuiteUserConfig     `msgpack:"userConfig"`
	UserChargedCurrency *UserChargedCurrency `msgpack:"userChargedCurrency"`
	UserTutorial        *UserTutorial        `msgpack:"userTutorial"`
	UserCards           []SuiteUserCard      `msgpack:"userCards"`
	UserDecks           []UserDeck           `msgpack:"userDecks"`
	UserCharacters      []SuiteUserCharacter `msgpack:"userCharacters"`
	UserUnits           []UserUnit           `msgpack:"userUnits"`
	UserAreas           []UserArea           `msgpack:"userAreas"`
	UserMusics          []UserMusic          `msgpack:"userMusics"`
	UserMusicVocals     []UserMusicVocal     `msgpack:"userMusicVocals"`
	UserFriends         []UserFriend         `msgpack:"userFriends"`
	UserSubscriptions   []map[string]any     `msgpack:"userSubscriptions"`
}

// UserGamedata is the account's core progress. Deck is the DeckID of the active team in UserDecks; Coin is the soft
// currency and VirtualCoin the virtual-live currency.
type UserGamedata struct {
	UserID      int64  `msgpack:"userId"`
	Name        string `msgpack:"name"`
	Rank        int    `msgpack:"rank"`
	Exp         int    `msgpack:"exp"`
	TotalExp    int    `msgpack:"totalExp"`
	Coin        int    `msgpack:"coin"`
	VirtualCoin int    `msgpack:"virtualCoin"`
	Deck        int    `msgpack:"deck"`
	LastLoginAt int64  `msgpack:"lastLoginAt"` // epoch milliseconds
}

// SuiteUserConfig is the account's full settings, a superset of the profile's UserConfig. DefaultMusicType is e.g.
// "sekai"; the two NaOptout fields are "on" or "off".
type SuiteUserConfig struct {
	FriendRequestScope              string `msgpack:"friendRequestScope"`
	DefaultMusicType                string `msgpack:"defaultMusicType"`
	IsDisplayLoginStatus            bool   `msgpack:"isDisplayLoginStatus"`
	NaOptoutAdvertisingType         string `msgpack:"naOptoutAdvertisingType"`
	NaOptoutSupportAndAnalyticsType string `msgpack:"naOptoutSupportAndAnalyticsType"`
}

// UserChargedCurrency is the account's crystal balance, split into free and paid crystals.
type UserChargedCurrency struct {
	Free int `msgpack:"free"`
	Paid int `msgpack:"paid"`

	// PaidUnitPrices was empty on the sampled account, so its element shape is unverified; kept as raw maps.
	PaidUnitPrices []map[string]any `msgpack:"paidUnitPrices"`
}

// UserTutorial is how far the account is through the tutorial; TutorialStatus is "start" on a new account.
type UserTutorial struct {
	TutorialStatus string `msgpack:"tutorialStatus"`
}

// SuiteUserCard is one owned card with its full progression, a superset of the profile's UserCard. CreatedAt is
// epoch milliseconds.
type SuiteUserCard struct {
	UserID                int64             `msgpack:"userId"`
	CardID                int               `msgpack:"cardId"`
	Level                 int               `msgpack:"level"`
	Exp                   int               `msgpack:"exp"`
	TotalExp              int               `msgpack:"totalExp"`
	SkillLevel            int               `msgpack:"skillLevel"`
	SkillExp              int               `msgpack:"skillExp"`
	TotalSkillExp         int               `msgpack:"totalSkillExp"`
	MasterRank            int               `msgpack:"masterRank"`
	DuplicateCount        int               `msgpack:"duplicateCount"`
	DefaultImage          string            `msgpack:"defaultImage"`          // "original" or "special_training"
	SpecialTrainingStatus string            `msgpack:"specialTrainingStatus"` // "not_doing" or "done"
	Episodes              []UserCardEpisode `msgpack:"episodes"`
	CreatedAt             int64             `msgpack:"createdAt"`
}

// UserCardEpisode is the read state of one of a card's side stories. ScenarioStatus is e.g. "unreleased" or
// "can_not_read"; ScenarioStatusReasons says why it cannot be read yet, e.g. "unread_before_scenario".
type UserCardEpisode struct {
	CardEpisodeID         int      `msgpack:"cardEpisodeId"`
	ScenarioStatus        string   `msgpack:"scenarioStatus"`
	ScenarioStatusReasons []string `msgpack:"scenarioStatusReasons"`
	IsNotSkipped          bool     `msgpack:"isNotSkipped"`
}

// SuiteUserCharacter is a character's rank with its exp, a superset of the profile's UserCharacter.
type SuiteUserCharacter struct {
	CharacterID   int `msgpack:"characterId"`
	CharacterRank int `msgpack:"characterRank"`
	Exp           int `msgpack:"exp"`
	TotalExp      int `msgpack:"totalExp"`
}

// UserUnit is the account's rank with one unit. Unit is e.g. "idol", "street", "piapro", or "none".
type UserUnit struct {
	UserID   int64  `msgpack:"userId"`
	Unit     string `msgpack:"unit"`
	Rank     int    `msgpack:"rank"`
	Exp      int    `msgpack:"exp"`
	TotalExp int    `msgpack:"totalExp"`
}

// UserArea is one world area's state for the account.
type UserArea struct {
	AreaID         int            `msgpack:"areaId"`
	UserAreaStatus UserAreaStatus `msgpack:"userAreaStatus"`

	// ActionSets and AreaItems were empty on the sampled account, so their element shapes are unverified.
	ActionSets []map[string]any `msgpack:"actionSets"`
	AreaItems  []map[string]any `msgpack:"areaItems"`
}

// UserAreaStatus is whether an area is unlocked; Status is "released" or "unreleased". The server omits
// UserAreaPlaylistStatus for areas without a playlist.
type UserAreaStatus struct {
	AreaID                 int                     `msgpack:"areaId"`
	Status                 string                  `msgpack:"status"`
	UserAreaPlaylistStatus *UserAreaPlaylistStatus `msgpack:"userAreaPlaylistStatus"`
}

// UserAreaPlaylistStatus is whether an area's playlist is unlocked; Status is "released" or "unreleased".
type UserAreaPlaylistStatus struct {
	AreaPlaylistID int    `msgpack:"areaPlaylistId"`
	Status         string `msgpack:"status"`
}

// UserMusic is a song the account has unlocked.
type UserMusic struct {
	MusicID int `msgpack:"musicId"`
}

// UserMusicVocal is a vocal version of a song the account has unlocked.
type UserMusicVocal struct {
	MusicID      int `msgpack:"musicId"`
	MusicVocalID int `msgpack:"musicVocalId"`
}

// UserPresent is an unclaimed item in the account's present box. ResourceType is e.g. "jewel", "coin", "card" or
// "music". The server omits ResourceID for currencies, ResourceLevel for most items, and ExpiredAt for presents that
// never expire, so those are pointers. Times are epoch milliseconds.
type UserPresent struct {
	PresentID        string `msgpack:"presentId"`
	Seq              int64  `msgpack:"seq"`
	ResourceType     string `msgpack:"resourceType"`
	ResourceID       *int   `msgpack:"resourceId"`
	ResourceLevel    *int   `msgpack:"resourceLevel"`
	ResourceQuantity int    `msgpack:"resourceQuantity"`
	Reason           string `msgpack:"reason"`
	GrantedAt        int64  `msgpack:"grantedAt"`
	ExpiredAt        *int64 `msgpack:"expiredAt"`
}

// PresentHistoryResponse is the game's GET user/{selfId}/present/history response: the presents the account claimed.
type PresentHistoryResponse struct {
	UserPresentHistories []UserPresentHistory `msgpack:"userPresentHistories"`
}

// UserPresentHistory is a claimed present. The server omits ResourceID for currencies (coin, jewel, virtual_coin) and
// sends ResourceLevel only for cards. ExpiredAt is ReceivedAt plus 30 days on every sampled entry, even for presents
// that never expire; it is a pointer as in UserPresent, though every sampled entry had one. Times are epoch
// milliseconds.
type UserPresentHistory struct {
	PresentID        string `msgpack:"presentId"`
	Seq              int64  `msgpack:"seq"`
	ResourceType     string `msgpack:"resourceType"`
	ResourceID       *int   `msgpack:"resourceId"`
	ResourceLevel    *int   `msgpack:"resourceLevel"`
	ResourceQuantity int    `msgpack:"resourceQuantity"`
	ReceivedAt       int64  `msgpack:"receivedAt"`
	ExpiredAt        *int64 `msgpack:"expiredAt"`
	Reason           string `msgpack:"reason"`
}

// ClaimPresentsResponse is the game's POST user/{selfId}/present response. ReceivedUserPresents holds the presents
// just claimed, in the present history's shape. UpdatedResources holds the changed account state, including the
// present box without them and the new balances of what was received.
type ClaimPresentsResponse struct {
	ReceivedUserPresents []UserPresentHistory `msgpack:"receivedUserPresents"`
	UpdatedResources     HomeUpdatedResources `msgpack:"updatedResources"`
}

// ReadTopicResponse is the game's PUT user/{selfId}/topic/{topicId} response: the account's base state, with
// UnreadUserTopics no longer listing the topic just read.
type ReadTopicResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// LiveResultVoiceResponse is the game's POST user/{selfId}/live-character-archive-voice/live-result response: the
// account's base state, with UserLiveCharacterArchiveVoice listing the voice line just unlocked.
type LiveResultVoiceResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// StartLiveRequest is the body of POST user/{selfId}/live, the song choice for a solo live. MusicDifficultyID is a
// row of the master data's music difficulties, not a level; MusicCategoryName picks the backdrop, e.g. "image" for
// the still background. BoostCount is how many boosts the result would spend.
type StartLiveRequest struct {
	MusicID           int    `msgpack:"musicId"`
	MusicDifficultyID int    `msgpack:"musicDifficultyId"`
	MusicVocalID      int    `msgpack:"musicVocalId"`
	DeckID            int    `msgpack:"deckId"`
	BoostCount        int    `msgpack:"boostCount"`
	IsAuto            bool   `msgpack:"isAuto"`
	MusicCategoryName string `msgpack:"musicCategoryName"`
}

// StartLiveResponse is the game's POST user/{selfId}/live response. UserLiveID names the play in the result's path.
type StartLiveResponse struct {
	UserLiveID       string               `msgpack:"userLiveId"`
	Skills           []LiveSkill          `msgpack:"skills"`
	ComboCutins      []LiveComboCutin     `msgpack:"comboCutins"`
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// LiveSkill is the card whose skill fires at one of a live's six skill slots; Seq is the slot, from 1. The sixth slot
// went to the deck leader in the sampled play.
type LiveSkill struct {
	Seq    int `msgpack:"seq"`
	CardID int `msgpack:"cardId"`
}

// LiveComboCutin is a cut-in a live can show for a pair of the deck's cards.
type LiveComboCutin struct {
	CardID1                int `msgpack:"cardId1"`
	CardID2                int `msgpack:"cardId2"`
	IngameCutinCharacterID int `msgpack:"ingameCutinCharacterId"`
}

// FinishLiveRequest is the body of PUT user/{selfId}/live/{userLiveId}, the result of a live StartLive opened: how
// the play went, as the score, the five judgement counts and the combo. Life is the life left at the end and TapCount
// a counter the client sends beside the judgements (what it counts is unverified). MusicCategoryName repeats the
// start's backdrop, IsMirrored the mirrored-chart option, and IngameCutinCharacterArchiveVoiceGroupIDs the cut-ins
// the play showed, for the voice archive.
type FinishLiveRequest struct {
	Score                                    int    `msgpack:"score"`
	PerfectCount                             int    `msgpack:"perfectCount"`
	GreatCount                               int    `msgpack:"greatCount"`
	GoodCount                                int    `msgpack:"goodCount"`
	BadCount                                 int    `msgpack:"badCount"`
	MissCount                                int    `msgpack:"missCount"`
	MaxCombo                                 int    `msgpack:"maxCombo"`
	Life                                     int    `msgpack:"life"`
	TapCount                                 int    `msgpack:"tapCount"`
	MusicCategoryName                        string `msgpack:"musicCategoryName"`
	IsMirrored                               bool   `msgpack:"isMirrored"`
	IngameCutinCharacterArchiveVoiceGroupIDs []int  `msgpack:"ingameCutinCharacterArchiveVoiceGroupIds"`
}

// FinishLiveResponse is the game's PUT user/{selfId}/live/{userLiveId} response to a result submitted with
// FinishLive. The server echoes the judgement counts and derives the rank, rewards and exp from them.
// The fields still raw were empty on the sampled play, so their element shapes are unverified.
type FinishLiveResponse struct {
	ScoreRank      string `msgpack:"scoreRank"` // e.g. "rank_c"
	Score          int    `msgpack:"score"`
	PerfectCount   int    `msgpack:"perfectCount"`
	GreatCount     int    `msgpack:"greatCount"`
	GoodCount      int    `msgpack:"goodCount"`
	BadCount       int    `msgpack:"badCount"`
	MissCount      int    `msgpack:"missCount"`
	MaxCombo       int    `msgpack:"maxCombo"`
	HighScoreFlg   bool   `msgpack:"highScoreFlg"`
	FullComboFlg   bool   `msgpack:"fullComboFlg"`
	FullPerfectFlg bool   `msgpack:"fullPerfectFlg"`

	UserExpResult         ExpResult           `msgpack:"userExpResult"`
	DeckCardExpResults    []DeckCardExpResult `msgpack:"deckCardExpResults"`
	BondsUpdateExpResults []BondsExpResult    `msgpack:"bondsUpdateExpResults"`
	UnitExpResults        []map[string]any    `msgpack:"unitExpResults"`
	UserDeck              UserDeck            `msgpack:"userDeck"`
	Boost                 *LiveBoost          `msgpack:"boost"`
	UserLivePoint         *UserLivePoint      `msgpack:"userLivePoint"`

	ScoreRankRewards            []LiveReward     `msgpack:"scoreRankRewards"`
	LimitedTermScoreRankRewards []map[string]any `msgpack:"limitedTermScoreRankRewards"`
	PlayerRankRewards           []map[string]any `msgpack:"playerRankRewards"`
	MusicAchievementRewards     []map[string]any `msgpack:"musicAchievementRewards"`
	UserMusicAchievements       []map[string]any `msgpack:"userMusicAchievements"`

	IsPreliminaryTournament         bool                             `msgpack:"isPreliminaryTournament"`
	IsEventMaintenance              bool                             `msgpack:"isEventMaintenance"`
	UserEventDeviceTransferRestrict *UserEventDeviceTransferRestrict `msgpack:"userEventDeviceTransferRestrict"`

	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`
}

// ExpResult is one exp gain: the level and exp before and after it. Exp is the progress within the level.
type ExpResult struct {
	BeforeTotalExp int `msgpack:"beforeTotalExp"`
	AfterTotalExp  int `msgpack:"afterTotalExp"`
	BeforeExp      int `msgpack:"beforeExp"`
	AfterExp       int `msgpack:"afterExp"`
	BeforeLevel    int `msgpack:"beforeLevel"`
	AfterLevel     int `msgpack:"afterLevel"`
}

// DeckCardExpResult is the exp one deck card gained; Index is its team slot, from 1.
type DeckCardExpResult struct {
	Index     int       `msgpack:"index"`
	ExpResult ExpResult `msgpack:"expResult"`
}

// BondsExpResult is the exp one pair of characters' bond gained. GrantedBondsRewards was empty on the sampled play.
type BondsExpResult struct {
	BondsGroupID        int              `msgpack:"bondsGroupId"`
	ExpResult           ExpResult        `msgpack:"expResult"`
	GrantedBondsRewards []map[string]any `msgpack:"grantedBondsRewards"`
}

// LiveBoost is the boost tier a live used: CostBoost boosts spent, and each rate the multiplier it applied.
type LiveBoost struct {
	ID             int  `msgpack:"id"`
	CostBoost      int  `msgpack:"costBoost"`
	IsEventOnly    bool `msgpack:"isEventOnly"`
	ExpRate        int  `msgpack:"expRate"`
	RewardRate     int  `msgpack:"rewardRate"`
	LivePointRate  int  `msgpack:"livePointRate"`
	EventPointRate int  `msgpack:"eventPointRate"`
	BondsExpRate   int  `msgpack:"bondsExpRate"`
}

// UserLivePoint is the live-mission progress a live added.
type UserLivePoint struct {
	AddNormalProgress       int `msgpack:"addNormalProgress"`
	AddDailyBonusProgress   int `msgpack:"addDailyBonusProgress"`
	LivePointBonusRemaining int `msgpack:"livePointBonusRemaining"`
	LiveMissionPeriodID     int `msgpack:"liveMissionPeriodId"`
}

// LiveReward is one item a live or a rewarded ad granted. The server omits ResourceID for currencies such as "coin".
type LiveReward struct {
	ResourceType string `msgpack:"resourceType"`
	ResourceID   *int   `msgpack:"resourceId"`
	Quantity     int    `msgpack:"quantity"`
}

// UserEventDeviceTransferRestrict is whether the account is barred from moving to another device mid-event.
type UserEventDeviceTransferRestrict struct {
	IsRestrictDeviceTransfer bool `msgpack:"isRestrictDeviceTransfer"`
}

// HomeRefreshResponse is the game's PUT user/{selfId}/home/refresh response. Each top-level field other than
// UpdatedResources answers one requested RefreshableType, and is nil (or false) when that type was not requested.
// The fields still raw were empty on the sampled account, so their element shapes are unverified.
type HomeRefreshResponse struct {
	UpdatedResources HomeUpdatedResources `msgpack:"updatedResources"`

	UserLoginBonuses        []UserLoginBonus `msgpack:"userLoginBonuses"`        // RefreshLoginBonus: bonuses claimed now
	NewPendingUserFriends   []map[string]any `msgpack:"newPendingUserFriends"`   // RefreshNewPendingFriendRequest
	ShouldReflectWebPayment bool             `msgpack:"shouldReflectWebPayment"` // RefreshWebPayments

	// RefreshStreamingVirtualLiveRewardStatus
	//nolint:lll // the field mirrors the game's key, which alone nearly fills the line.
	ReceivableRewardStreamingVirtualLiveSchedules []map[string]any `msgpack:"receivableRewardStreamingVirtualLiveSchedules"`
	// RefreshReceivableUnprocessedSerialCodeCampaign
	ReceivableUnprocessedSerialCodeCampaignIDs []any `msgpack:"receivableUnprocessedSerialCodeCampaignIds"`
	// RefreshGetDisplayableOfflineEventInfo
	DisplayableOfflineEventIDs []any `msgpack:"displayableOfflineEventIds"`
}

// HomeUpdatedResources is the updatedResources a write returns: a home refresh, present claim, topic read or live.
// The server sends only the resources that changed, so any field may be absent: a nil slice or pointer means the key
// was not sent, an empty slice that it was sent empty. Only shapes observed on a live capture are decoded; the raw
// fields were empty there.
type HomeUpdatedResources struct {
	Now                    int64                   `msgpack:"now"` // epoch milliseconds
	UserGamedata           *UserGamedata           `msgpack:"userGamedata"`
	UserPresents           []UserPresent           `msgpack:"userPresents"`
	UserLoginBonuses       []UserLoginBonus        `msgpack:"userLoginBonuses"`
	UserHonorMissions      []UserHonorMission      `msgpack:"userHonorMissions"`
	UserInformations       []Information           `msgpack:"userInformations"`
	UnreadUserTopics       []UserTopic             `msgpack:"unreadUserTopics"`
	UserHomeBanners        []UserHomeBanner        `msgpack:"userHomeBanners"`
	UserRecommendgls       []UserRecommendgl       `msgpack:"userRecommendgls"`
	UserGachaCeilExchanges []UserGachaCeilExchange `msgpack:"userGachaCeilExchanges"`
	UserMaterialExchanges  []UserMaterialExchange  `msgpack:"userMaterialExchanges"`
	//nolint:lll // the field mirrors the game's key, which alone nearly fills the line.
	UserHomeBillingShopDailyRandomItems []UserHomeBillingShopDailyRandomItem `msgpack:"userHomeBillingShopDailyRandomItems"`
	UserRankMatchResult                 *UserRankMatchResult                 `msgpack:"userRankMatchResult"`
	UserViewableAppeal                  *UserViewableAppeal                  `msgpack:"userViewableAppeal"`
	UserChargedCurrency                 *UserChargedCurrency                 `msgpack:"userChargedCurrency"`
	UserMaterials                       []UserMaterial                       `msgpack:"userMaterials"`
	UserBeginnerMissionV2s              []UserBeginnerMissionV2              `msgpack:"userBeginnerMissionV2s"`
	UserCards                           []SuiteUserCard                      `msgpack:"userCards"`
	UserPracticeTickets                 []UserPracticeTicket                 `msgpack:"userPracticeTickets"`
	UserBoost                           *UserBoost                           `msgpack:"userBoost"`
	UserBonds                           []UserBond                           `msgpack:"userBonds"`
	UserMusicResults                    []UserMusicResult                    `msgpack:"userMusicResults"`
	UserLiveCharacterArchiveVoice       *UserLiveCharacterArchiveVoice       `msgpack:"userLiveCharacterArchiveVoice"`
	UserCharacterMissionV2s             []UserCharacterMissionV2             `msgpack:"userCharacterMissionV2s"`
	UserEventMissions                   []UserEventMission                   `msgpack:"userEventMissions"`
	UserLiveMissions                    []UserLiveMission                    `msgpack:"userLiveMissions"`
	UserWeeklyMissionGls                []UserWeeklyMissionGl                `msgpack:"userWeeklyMissionGls"`
	UserMusics                          []UserMusic                          `msgpack:"userMusics"`
	UserMusicVocals                     []UserMusicVocal                     `msgpack:"userMusicVocals"`
	UserShops                           []UserShop                           `msgpack:"userShops"`
	UserMissionStatuses                 []UserMissionStatus                  `msgpack:"userMissionStatuses"`
	UserAdRewardGls                     []UserAdRewardGl                     `msgpack:"userAdRewardGls"`

	RefreshableTypes      []any            `msgpack:"refreshableTypes"`
	UserFriends           []UserFriend     `msgpack:"userFriends"`
	UserBlocks            []UserBlock      `msgpack:"userBlocks"`
	UserBillingRefunds    []map[string]any `msgpack:"userBillingRefunds"`
	UserUnprocessedOrders []map[string]any `msgpack:"userUnprocessedOrders"`
}

// UserMaterial is how many of one material the account holds.
type UserMaterial struct {
	MaterialID int `msgpack:"materialId"`
	Quantity   int `msgpack:"quantity"`
}

// UserBeginnerMissionV2 is the account's progress on one beginner mission. IsNewAchieved was false on every sampled
// entry, so what sets it is unverified.
type UserBeginnerMissionV2 struct {
	BeginnerMissionV2ID int  `msgpack:"beginnerMissionV2Id"`
	Progress            int  `msgpack:"progress"`
	IsNewAchieved       bool `msgpack:"isNewAchieved"`
}

// UserPracticeTicket is how many of one practice ticket the account holds.
type UserPracticeTicket struct {
	UserID           int64 `msgpack:"userId"`
	PracticeTicketID int   `msgpack:"practiceTicketId"`
	Quantity         int   `msgpack:"quantity"`
}

// UserBoost is the account's boost (live bonus) balance. RecoveryAt is epoch milliseconds.
type UserBoost struct {
	Current    int   `msgpack:"current"`
	RecoveryAt int64 `msgpack:"recoveryAt"`
}

// UserBond is the rank of one pair of characters' bond.
type UserBond struct {
	BondsGroupID int `msgpack:"bondsGroupId"`
	Rank         int `msgpack:"rank"`
	Exp          int `msgpack:"exp"`
}

// UserMusicResult is the account's best result on one song, difficulty and play type. PlayType is "solo" or
// "multi"; PlayResult was "clear" on every sampled entry.
type UserMusicResult struct {
	MusicID             int    `msgpack:"musicId"`
	MusicDifficultyType string `msgpack:"musicDifficultyType"`
	PlayType            string `msgpack:"playType"`
	PlayResult          string `msgpack:"playResult"`
	HighScore           int    `msgpack:"highScore"`
	FullComboFlg        bool   `msgpack:"fullComboFlg"`
	FullPerfectFlg      bool   `msgpack:"fullPerfectFlg"`
	MvpCount            int    `msgpack:"mvpCount"`
	SuperStarCount      int    `msgpack:"superStarCount"`
}

// UserLiveCharacterArchiveVoice lists the in-live voice lines the account has unlocked in the voice archive.
type UserLiveCharacterArchiveVoice struct {
	CharacterArchiveVoiceGroupIDs []int `msgpack:"characterArchiveVoiceGroupIds"`
}

// UserCharacterMissionV2 is the account's progress on one character mission line. CharacterMissionType is e.g.
// "collect_stamp" or "play_live". AchievedMissions was empty on every sampled entry.
type UserCharacterMissionV2 struct {
	CharacterMissionType string `msgpack:"characterMissionType"`
	CharacterID          int    `msgpack:"characterId"`
	Progress             int    `msgpack:"progress"`
	AchievedMissions     []any  `msgpack:"achievedMissions"`
}

// UserEventMission is the account's progress on one event mission. EventMissionCategory is "achieve", "bonus" or
// "daily"; UpdatedAt is epoch milliseconds. AchievedMissionIDs was empty on every sampled entry.
type UserEventMission struct {
	EventID              int    `msgpack:"eventId"`
	EventMissionCategory string `msgpack:"eventMissionCategory"`
	EventMissionType     string `msgpack:"eventMissionType"`
	Progress             int    `msgpack:"progress"`
	UpdatedAt            int64  `msgpack:"updatedAt"`
	AchievedMissionIDs   []any  `msgpack:"achievedMissionIds"`
}

// UserLiveMission is the account's live-mission (live pass) progress for one period. LiveMissionStatus was "free"
// on the sampled account; PaidProgress is presumably the paid track. AchievedMissionIDs was empty.
type UserLiveMission struct {
	LiveMissionPeriodID int    `msgpack:"liveMissionPeriodId"`
	LiveMissionStatus   string `msgpack:"liveMissionStatus"`
	Progress            int    `msgpack:"progress"`
	PaidProgress        int    `msgpack:"paidProgress"`
	AchievedMissionIDs  []any  `msgpack:"achievedMissionIds"`
}

// UserWeeklyMissionGl is the account's progress on one weekly mission. UpdatedAt is epoch milliseconds.
// AchievedMissionIDs was empty on every sampled entry.
type UserWeeklyMissionGl struct {
	WeeklyMissionGlID  int   `msgpack:"weeklyMissionGlId"`
	Progress           int   `msgpack:"progress"`
	UpdatedAt          int64 `msgpack:"updatedAt"`
	AchievedMissionIDs []any `msgpack:"achievedMissionIds"`
}

// UserLoginBonus is a login bonus the account received. LoginBonusType is "normal" or "limited"; Progress is the day
// reached in the bonus's cycle; ReceivedAt is epoch milliseconds. DisplayTexts was empty on the sampled account.
type UserLoginBonus struct {
	UserID         int64  `msgpack:"userId"`
	LoginBonusID   int    `msgpack:"loginBonusId"`
	LoginBonusType string `msgpack:"loginBonusType"`
	Progress       int    `msgpack:"progress"`
	ReceivedAt     int64  `msgpack:"receivedAt"`
	DisplayTexts   []any  `msgpack:"displayTexts"`
}

// UserHonorMission is the account's progress on one honor mission line. HonorMissionType is e.g. "login_total",
// "login_continued" or "collect_stamp". AchievedMissionIDs was empty on the sampled account.
type UserHonorMission struct {
	HonorMissionType   string `msgpack:"honorMissionType"`
	Progress           int    `msgpack:"progress"`
	AchievedMissionIDs []any  `msgpack:"achievedMissionIds"`
}

// UserTopic is a topic the account has not read; TopicStatus is "unread".
type UserTopic struct {
	UserID      int64  `msgpack:"userId"`
	TopicID     int    `msgpack:"topicId"`
	TopicStatus string `msgpack:"topicStatus"`
}

// UserHomeBanner is a banner on the account's home screen. TransitionDestinationType is where a tap leads, e.g.
// "gacha", "event", "virtual_live" or "web"; the server omits TransitionDestinationID and URL when the destination
// needs none. Times are epoch milliseconds.
type UserHomeBanner struct {
	HomeBannerID              int     `msgpack:"homeBannerId"`
	HomeBannerType            string  `msgpack:"homeBannerType"` // e.g. "general", "subscription"
	Seq                       int     `msgpack:"seq"`
	Name                      string  `msgpack:"name"`
	AssetbundleName           string  `msgpack:"assetbundleName"`
	TransitionDestinationType string  `msgpack:"transitionDestinationType"`
	TransitionDestinationID   *int    `msgpack:"transitionDestinationId"`
	URL                       *string `msgpack:"url"`
	StartAt                   int64   `msgpack:"startAt"`
	EndAt                     int64   `msgpack:"endAt"`
}

// UserRecommendgl is a recommendation pop-up shown on the home screen. Frequency is e.g. "once"; the transition
// fields say where it leads, as on UserHomeBanner. Times are epoch milliseconds.
type UserRecommendgl struct {
	RecommendglID             int    `msgpack:"recommendglId"`
	Seq                       int    `msgpack:"seq"`
	Name                      string `msgpack:"name"`
	AssetbundleName           string `msgpack:"assetbundleName"`
	Frequency                 string `msgpack:"frequency"`
	TransitionDestinationType string `msgpack:"transitionDestinationType"`
	TransitionDestinationID   int    `msgpack:"transitionDestinationId"`
	StartAt                   int64  `msgpack:"startAt"`
	EndAt                     int64  `msgpack:"endAt"`
}

// UserGachaCeilExchange is the account's state for one gacha pity exchange. ExchangeStatus is "exchangeable",
// "out_period" or "not_released_gl"; the server sends ExchangeRemaining only for some exchanges.
type UserGachaCeilExchange struct {
	UserID              int64  `msgpack:"userId"`
	GachaCeilExchangeID int    `msgpack:"gachaCeilExchangeId"`
	ExchangeStatus      string `msgpack:"exchangeStatus"`
	ExchangeRemaining   *int   `msgpack:"exchangeRemaining"`
}

// UserMaterialExchange is the account's state for one material-shop item. ExchangeStatus takes the same values as on
// UserGachaCeilExchange. ExchangeRemaining is sent only for limited items and RefreshedAt (epoch milliseconds) only
// for items whose stock resets.
type UserMaterialExchange struct {
	UserID             int64  `msgpack:"userId"`
	MaterialExchangeID int    `msgpack:"materialExchangeId"`
	ExchangeStatus     string `msgpack:"exchangeStatus"`
	ExchangeCount      int    `msgpack:"exchangeCount"`
	TotalExchangeCount int    `msgpack:"totalExchangeCount"`
	ExchangeRemaining  *int   `msgpack:"exchangeRemaining"`
	RefreshedAt        *int64 `msgpack:"refreshedAt"`
}

// UserHomeBillingShopDailyRandomItem is one of the paid shop's daily rotating items. Times are epoch milliseconds.
type UserHomeBillingShopDailyRandomItem struct {
	Seq                          int   `msgpack:"seq"`
	BillingShopItemID            int   `msgpack:"billingShopItemId"`
	HomeBillingShopItemChildGlID int   `msgpack:"homeBillingShopItemChildGlId"`
	StartAt                      int64 `msgpack:"startAt"`
	EndAt                        int64 `msgpack:"endAt"`
}

// UserRankMatchResult is the account's pending ranked-match result. LiveStatus is "none" and LiveID empty when there
// is none.
type UserRankMatchResult struct {
	LiveID     string `msgpack:"liveId"`
	LiveStatus string `msgpack:"liveStatus"`
}

// UserViewableAppeal lists the appeal pop-ups the account may be shown.
type UserViewableAppeal struct {
	AppealIDs []int `msgpack:"appealIds"`
}

// UserFriend is one friend or friend request of the account. FriendStatus is "sent_request" for a request the account
// sent, "pending_request" for one not yet answered, both expiring at RequestExpiredAt (epoch milliseconds), or
// "friend" once accepted at ApprovedAt; Message is the note sent with it. ApprovedAt is nil on a request.
type UserFriend struct {
	OpponentUserID            int64             `msgpack:"opponentUserId"`
	FriendStatus              string            `msgpack:"friendStatus"`
	IsFavorite                bool              `msgpack:"isFavorite"`
	Message                   string            `msgpack:"message"`
	RequestExpiredAt          int64             `msgpack:"requestExpiredAt"`
	ApprovedAt                *int64            `msgpack:"approvedAt"`
	UserLoginStatus           UserLoginStatus   `msgpack:"userLoginStatus"`
	OpponentUserFriendProfile UserFriendProfile `msgpack:"opponentUserFriendProfile"`
}

// UserLoginStatus is whether the other player is online; LoginStatus is e.g. "online" or "offline".
// LoginStatusUpdatedAt (epoch milliseconds) was sent only with "online" in the samples.
type UserLoginStatus struct {
	LoginStatus          string `msgpack:"loginStatus"`
	LoginStatusUpdatedAt *int64 `msgpack:"loginStatusUpdatedAt"`
}

// UserFriendProfile is the summary of the other player shown in the friend list: their name, profile, and the card
// they show as their icon. UserHonorMissions and UserPlayerFrames were empty in the sample, so they stay raw maps.
type UserFriendProfile struct {
	Name                               string             `msgpack:"name"`
	UserProfile                        UserProfile        `msgpack:"userProfile"`
	UserCard                           UserCard           `msgpack:"userCard"`
	UserProfileHonors                  []UserProfileHonor `msgpack:"userProfileHonors"`
	IsMysekaiOwnerAcceptVisitForFriend bool               `msgpack:"isMysekaiOwnerAcceptVisitForFriend"`

	UserHonorMissions []map[string]any `msgpack:"userHonorMissions"`
	UserPlayerFrames  []map[string]any `msgpack:"userPlayerFrames"`
}
