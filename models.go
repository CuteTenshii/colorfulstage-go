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

// InformationResponse is the game's GET information response: every in-game notice, past, current and scheduled.
// It needs no sign-in.
type InformationResponse struct {
	Informations []Information `msgpack:"informations"`
}

// Information is one in-game notice. Path is the notice page, relative to the game's web host for an "internal"
// BrowseType; StartAt/EndAt are epoch milliseconds and StartAt can lie in the future. BannerAssetbundleName is a
// pointer because the server omits it for notices without a banner.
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
