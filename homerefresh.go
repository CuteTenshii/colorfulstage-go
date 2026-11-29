package colorfulstage

import (
	"context"
	"net/http"
)

// RefreshableType names one thing a home refresh asks the server to check. Each type requested adds its own key to
// HomeRefreshResponse; the server rejects a refresh that requests none.
type RefreshableType string

// The refreshable types the game client sends, in the order it sends them.
const (
	RefreshNewPendingFriendRequest                 RefreshableType = "new_pending_friend_request"
	RefreshLoginBonus                              RefreshableType = "login_bonus"
	RefreshUserReportThanksMessage                 RefreshableType = "user_report_thanks_message"
	RefreshStreamingVirtualLiveRewardStatus        RefreshableType = "streaming_virtual_live_reward_status"
	RefreshWebPayments                             RefreshableType = "web_payments"
	RefreshReceivableUnprocessedSerialCodeCampaign RefreshableType = "receivable_unprocessed_serial_code_campaign"
	RefreshGetDisplayableOfflineEventInfo          RefreshableType = "get_displayable_offline_event_info"
)

// homeRefreshIsAdult is the isAdult flag every captured client refresh carries.
const homeRefreshIsAdult = true

// FullRefreshTypes returns the seven types the game client sends in its full home refresh, the one that claims the
// daily login bonus. HomeRefresh sends these when called with no types.
func FullRefreshTypes() []RefreshableType {
	return []RefreshableType{
		RefreshNewPendingFriendRequest,
		RefreshLoginBonus,
		RefreshUserReportThanksMessage,
		RefreshStreamingVirtualLiveRewardStatus,
		RefreshWebPayments,
		RefreshReceivableUnprocessedSerialCodeCampaign,
		RefreshGetDisplayableOfflineEventInfo,
	}
}

// LightRefreshTypes returns the four types the game client sends in its lighter home refresh, which leaves out the
// login bonus, report-thanks message and streaming virtual live rewards.
func LightRefreshTypes() []RefreshableType {
	return []RefreshableType{
		RefreshNewPendingFriendRequest,
		RefreshWebPayments,
		RefreshReceivableUnprocessedSerialCodeCampaign,
		RefreshGetDisplayableOfflineEventInfo,
	}
}

// homeRefreshRequest is the body of PUT user/{selfId}/home/refresh.
type homeRefreshRequest struct {
	RefreshableTypes []RefreshableType `msgpack:"refreshableTypes"`
	IsAdult          bool              `msgpack:"isAdult"`
}

// HomeRefresh runs the home-screen refresh for the signed-in account and returns what changed. With no types it sends
// FullRefreshTypes, matching the game client's full refresh; otherwise it sends exactly the types given (see
// LightRefreshTypes for the client's lighter set). It writes account state: a refresh that requests
// RefreshLoginBonus claims the day's login bonus. The server answers any other user id with 403, so it takes none.
// Returns ErrNotConfigured when the service account is unset.
func (c *Client) HomeRefresh(ctx context.Context, types ...RefreshableType) (HomeRefreshResponse, error) {
	if len(types) == 0 {
		types = FullRefreshTypes()
	}
	req := homeRefreshRequest{RefreshableTypes: types, IsAdult: homeRefreshIsAdult}

	var resp HomeRefreshResponse
	if err := c.Call(ctx, http.MethodPut, "user/"+c.userID+"/home/refresh", req, &resp); err != nil {
		return HomeRefreshResponse{}, err
	}
	return resp, nil
}
