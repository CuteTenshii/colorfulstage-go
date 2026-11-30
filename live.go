package colorfulstage

import (
	"context"
	"net/http"
)

// StartLive opens a solo live for the signed-in account and returns its UserLiveID, with the card the server picked
// for each skill slot and the combo cut-ins the play can show. It spends nothing: the boosts in BoostCount are
// charged when the result is submitted with FinishLive. Returns ErrNotConfigured when the service account is unset.
func (c *Client) StartLive(ctx context.Context, live StartLiveRequest) (StartLiveResponse, error) {
	var resp StartLiveResponse
	if err := c.Call(ctx, http.MethodPost, "user/"+c.userID+"/live", live, &resp); err != nil {
		return StartLiveResponse{}, err
	}
	return resp, nil
}

// FinishLive submits the result of a live StartLive opened, by the UserLiveID it returned, and returns the rank,
// rewards and exp gains the play earned, plus the account state it changed. The start's boosts are charged here.
// The server derives the rank from the counts alone; nothing in the result is signed. Returns ErrNotConfigured when
// the service account is unset.
func (c *Client) FinishLive(
	ctx context.Context, userLiveID string, result FinishLiveRequest,
) (FinishLiveResponse, error) {
	var resp FinishLiveResponse
	if err := c.Call(ctx, http.MethodPut, "user/"+c.userID+"/live/"+userLiveID, result, &resp); err != nil {
		return FinishLiveResponse{}, err
	}
	return resp, nil
}

// UnlockLiveResultVoice adds the voice line a character spoke on a solo live's results screen to the account's voice
// archive, by the UserLiveID StartLive returned, and returns the account state it changed. The client sends it after
// the result. Returns ErrNotConfigured when the service account is unset.
func (c *Client) UnlockLiveResultVoice(
	ctx context.Context, userLiveID string, voiceGroupID int,
) (LiveResultVoiceResponse, error) {
	req := liveResultVoiceRequest{VoiceGroupID: voiceGroupID, LiveType: liveTypeSolo, UserLiveID: userLiveID}

	var resp LiveResultVoiceResponse
	path := "user/" + c.userID + "/live-character-archive-voice/live-result"
	if err := c.Call(ctx, http.MethodPost, path, req, &resp); err != nil {
		return LiveResultVoiceResponse{}, err
	}
	return resp, nil
}
