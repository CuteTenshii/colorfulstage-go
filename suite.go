package colorfulstage

import (
	"context"
	"net/http"
	"net/url"
)

// SuiteKey names one section of the account state for a partial GetSuite. Its value is the section's key in the
// game's singular snake_case form (user_card for userCards); the server silently ignores a name it does not know.
type SuiteKey string

// The sections SuiteResponse decodes beyond the base set every partial read carries.
const (
	SuiteKeyUserGamedata        SuiteKey = "user_gamedata"
	SuiteKeyUserProfile         SuiteKey = "user_profile"
	SuiteKeyUserConfig          SuiteKey = "user_config"
	SuiteKeyUserChargedCurrency SuiteKey = "user_charged_currency"
	SuiteKeyUserTutorial        SuiteKey = "user_tutorial"
	SuiteKeyUserCards           SuiteKey = "user_card"
	SuiteKeyUserDecks           SuiteKey = "user_deck"
	SuiteKeyUserCharacters      SuiteKey = "user_character"
	SuiteKeyUserUnits           SuiteKey = "user_unit"
	SuiteKeyUserAreas           SuiteKey = "user_area"
	SuiteKeyUserMusics          SuiteKey = "user_music"
	SuiteKeyUserMusicVocals     SuiteKey = "user_music_vocal"
	SuiteKeyUserFriends         SuiteKey = "user_friend"
	SuiteKeyUserSubscriptions   SuiteKey = "user_subscription"
)

// GetSuite fetches the signed-in account's state. The path is suite/user/{selfId}: the server answers any other user
// id with 403, so it cannot read another player.
//
// With no keys it is a full read, every section at once (several MB even for a new account). With keys it is a
// partial read: the server returns the small base set of home-screen sections plus the sections named, which costs
// about a tenth as much. Returns ErrNotConfigured when the service account is unset.
func (c *Client) GetSuite(ctx context.Context, keys ...SuiteKey) (SuiteResponse, error) {
	path := "suite/user/" + c.userID
	if len(keys) > 0 {
		q := url.Values{"isForceAllReload": {"false"}}
		for _, k := range keys {
			q.Add("name", string(k))
		}
		path += "?" + q.Encode()
	}

	var resp SuiteResponse
	if err := c.Call(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return SuiteResponse{}, err
	}
	return resp, nil
}
