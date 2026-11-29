package colorfulstage

import (
	"context"
	"net/http"
)

// GetInvitations fetches the service account's friend-invitation (referral) records. The server only serves this for
// the signed-in account, answering 403 for any other user id, so it takes no id. Returns ErrNotConfigured when the
// service account is unset.
func (c *Client) GetInvitations(ctx context.Context) (InvitationResponse, error) {
	var resp InvitationResponse
	if err := c.Call(ctx, http.MethodGet, "user/"+c.userID+"/invitation", nil, &resp); err != nil {
		return InvitationResponse{}, err
	}
	return resp, nil
}
