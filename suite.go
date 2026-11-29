package colorfulstage

import (
	"context"
	"net/http"
)

// GetSuite fetches the signed-in account's full state. The path is suite/user/{selfId}: the server answers any other
// user id with 403, so it cannot read another player. The response is several MB even for a new account. Returns
// ErrNotConfigured when the service account is unset.
func (c *Client) GetSuite(ctx context.Context) (SuiteResponse, error) {
	var resp SuiteResponse
	if err := c.Call(ctx, http.MethodGet, "suite/user/"+c.userID, nil, &resp); err != nil {
		return SuiteResponse{}, err
	}
	return resp, nil
}
