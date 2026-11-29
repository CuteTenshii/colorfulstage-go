package colorfulstage

import (
	"context"
	"net/http"
)

// GetAgeInfo fetches the age record the server keeps for the signed-in account. The path carries the na region
// segment (user/na/{selfId}/legal/ageinfo) and the server answers 403 for any other user id, so it takes no id.
// Returns ErrNotConfigured when the service account is unset.
func (c *Client) GetAgeInfo(ctx context.Context) (AgeInfoResponse, error) {
	var resp AgeInfoResponse
	if err := c.Call(ctx, http.MethodGet, "user/na/"+c.userID+"/legal/ageinfo", nil, &resp); err != nil {
		return AgeInfoResponse{}, err
	}
	return resp, nil
}
