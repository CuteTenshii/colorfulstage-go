package colorfulstage

import (
	"context"
	"net/http"
)

// GetPresentHistory fetches the presents the signed-in account has claimed from its present box. The server answers
// any other user id with 403, so it takes none. Returns ErrNotConfigured when the service account is unset.
func (c *Client) GetPresentHistory(ctx context.Context) (PresentHistoryResponse, error) {
	var resp PresentHistoryResponse
	if err := c.Call(ctx, http.MethodGet, "user/"+c.userID+"/present/history", nil, &resp); err != nil {
		return PresentHistoryResponse{}, err
	}
	return resp, nil
}
