package colorfulstage

import (
	"context"
	"net/http"
)

// LoginStatus is where in the game a player is, as friends see it in UserLoginStatus.
type LoginStatus string

const (
	// LoginStatusOwnMySekai is what the client sends on entering the player's own MySEKAI.
	LoginStatusOwnMySekai LoginStatus = "own_mysekai"
	// LoginStatusOffline is what the friend list shows for a player who is not in the game.
	LoginStatusOffline LoginStatus = "offline"
)

// SetLoginStatus reports where in the game the signed-in account is, which its friends then see. The server answers
// with an empty map. Returns ErrNotConfigured when the service account is unset.
func (c *Client) SetLoginStatus(ctx context.Context, status LoginStatus) error {
	path := "user/" + c.userID + "/login-status"
	return c.Call(ctx, http.MethodPut, path, loginStatusRequest{LoginStatus: string(status)}, nil)
}
