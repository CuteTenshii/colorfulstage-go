package colorfulstage

import (
	"context"
	"net/http"
	"strconv"
)

// ReadTopic marks one of the signed-in account's unread topics (the TopicID of a UserTopic) as read, and returns the
// account's base state without it. The server answers an unknown or already-read topic with 409. Returns
// ErrNotConfigured when the service account is unset.
func (c *Client) ReadTopic(ctx context.Context, topicID int) (ReadTopicResponse, error) {
	path := "user/" + c.userID + "/topic/" + strconv.Itoa(topicID)

	var resp ReadTopicResponse
	if err := c.Call(ctx, http.MethodPut, path, emptyRequest{}, &resp); err != nil {
		return ReadTopicResponse{}, err
	}
	return resp, nil
}
