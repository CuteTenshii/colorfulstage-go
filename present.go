package colorfulstage

import (
	"context"
	"errors"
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

// ClaimPresents claims presents from the signed-in account's present box, by the PresentID of their UserPresent
// entries, and returns what was received and the account state it changed. The server answers an unknown or
// already-claimed id with 409. It fails before sending anything when given no ids. Returns ErrNotConfigured when the
// service account is unset.
func (c *Client) ClaimPresents(ctx context.Context, presentIDs ...string) (ClaimPresentsResponse, error) {
	if len(presentIDs) == 0 {
		return ClaimPresentsResponse{}, errors.New("colorfulstage: no present ids to claim")
	}
	req := claimPresentsRequest{PresentIDs: presentIDs}

	var resp ClaimPresentsResponse
	if err := c.Call(ctx, http.MethodPost, "user/"+c.userID+"/present", req, &resp); err != nil {
		return ClaimPresentsResponse{}, err
	}
	return resp, nil
}
