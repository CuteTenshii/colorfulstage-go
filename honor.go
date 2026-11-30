package colorfulstage

import (
	"context"
	"net/http"
)

// SetProfileHonors replaces the titles the signed-in account displays on its profile with honors, one per display
// slot (Seq), and returns the account's base state. With no honors it clears every slot. Returns ErrNotConfigured
// when the service account is unset.
func (c *Client) SetProfileHonors(ctx context.Context, honors ...ProfileHonor) (ProfileHonorResponse, error) {
	// A nil slice would encode as nil; the client sends an empty array to clear the slots.
	req := profileHonorRequest{ProfileHonors: append([]ProfileHonor{}, honors...)}

	var resp ProfileHonorResponse
	if err := c.Call(ctx, http.MethodPut, "user/"+c.userID+"/profile-honor", req, &resp); err != nil {
		return ProfileHonorResponse{}, err
	}
	return resp, nil
}
