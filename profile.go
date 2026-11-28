package colorfulstage

import (
	"context"
	"net/http"
)

// GetProfile fetches a player's public profile by in-game user id. The path is user/{selfId}/{targetId}/profile: the
// service account views the target. Returns ErrNotConfigured when the service account is unset, and ErrNotFound for an
// unknown player.
func (c *Client) GetProfile(ctx context.Context, userID string) (UserProfileResponse, error) {
	var resp UserProfileResponse
	if err := c.Call(ctx, http.MethodGet, "user/"+c.userID+"/"+userID+"/profile", nil, &resp); err != nil {
		return UserProfileResponse{}, err
	}
	return resp, nil
}
