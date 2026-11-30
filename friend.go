package colorfulstage

import (
	"context"
	"net/http"
	"strconv"
)

// FriendRequestLocation is the screen a friend request was sent from, as the client reports it.
type FriendRequestLocation string

// FriendRequestLocationIDSearch is a request sent after looking the player up by their user id.
const FriendRequestLocationIDSearch FriendRequestLocation = "id_search"

// SendFriendRequest sends the player opponentID a friend request carrying message, reported as sent from location,
// and returns the account state it changed, including the friend list with the new request as "sent_request".
// Returns ErrNotConfigured when the service account is unset.
func (c *Client) SendFriendRequest(
	ctx context.Context, opponentID int64, message string, location FriendRequestLocation,
) (FriendResponse, error) {
	req := friendRequestRequest{Message: message, FriendRequestSentLocation: string(location)}

	var resp FriendResponse
	if err := c.Call(ctx, http.MethodPost, c.friendPath(opponentID), req, &resp); err != nil {
		return FriendResponse{}, err
	}
	return resp, nil
}

// CancelFriendRequest withdraws the pending friend request the signed-in account sent to opponentID, and returns the
// account state it changed, including the friend list as it stands afterwards. Returns ErrNotConfigured when the
// service account is unset.
func (c *Client) CancelFriendRequest(ctx context.Context, opponentID int64) (FriendResponse, error) {
	var resp FriendResponse
	path := c.friendPath(opponentID) + "?type=cancel_friend_request"
	if err := c.Call(ctx, http.MethodDelete, path, nil, &resp); err != nil {
		return FriendResponse{}, err
	}
	return resp, nil
}

// AcceptFriendRequest accepts the pending friend request opponentID sent to the signed-in account, and returns the
// account state it changed, including the friend list with opponentID now a "friend". The client sends an encrypted
// empty body, which emptyBody reproduces. Returns ErrNotConfigured when the service account is unset.
func (c *Client) AcceptFriendRequest(ctx context.Context, opponentID int64) (FriendResponse, error) {
	var resp FriendResponse
	if err := c.Call(ctx, http.MethodPut, c.friendPath(opponentID), emptyBody{}, &resp); err != nil {
		return FriendResponse{}, err
	}
	return resp, nil
}

// BlockUser blocks the player opponentID for the signed-in account, and returns the account state it changed,
// including the block list with the new entry. Returns ErrNotConfigured when the service account is unset.
func (c *Client) BlockUser(ctx context.Context, opponentID int64) (BlockResponse, error) {
	req := blockRequest{UserID: wireUserID(c.userID), OpponentUserID: wireUserID(strconv.FormatInt(opponentID, 10))}

	var resp BlockResponse
	if err := c.Call(ctx, http.MethodPost, c.blockPath(opponentID), req, &resp); err != nil {
		return BlockResponse{}, err
	}
	return resp, nil
}

// UnblockUser lifts the signed-in account's block on opponentID, and returns the account state it changed, including
// the block list without it. Returns ErrNotConfigured when the service account is unset.
func (c *Client) UnblockUser(ctx context.Context, opponentID int64) (BlockResponse, error) {
	var resp BlockResponse
	if err := c.Call(ctx, http.MethodDelete, c.blockPath(opponentID), nil, &resp); err != nil {
		return BlockResponse{}, err
	}
	return resp, nil
}

func (c *Client) friendPath(opponentID int64) string {
	return "user/" + c.userID + "/friend/" + strconv.FormatInt(opponentID, 10)
}

func (c *Client) blockPath(opponentID int64) string {
	return "user/" + c.userID + "/block/" + strconv.FormatInt(opponentID, 10)
}
