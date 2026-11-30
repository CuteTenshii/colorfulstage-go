package colorfulstage

import (
	"context"
	"net/http"
	"strconv"
)

// AdRewardNoShopItem is the shopItemID the client claims with for an ad that grants no shop item, such as ad 8 (the
// game's "Auto-play today" ad).
const AdRewardNoShopItem = -1

// StartAdReward records that the signed-in account started watching the rewarded ad adRewardID, as the client does
// when the ad begins, and returns that ad's state with the new LastPlayStartAt. It grants nothing: ClaimAdReward
// does, once the ad has finished.
func (c *Client) StartAdReward(ctx context.Context, adRewardID int) (UserAdRewardGl, error) {
	var resp UserAdRewardGl
	if err := c.Call(ctx, http.MethodPost, adRewardPath(c.userID, adRewardID), startAdRewardRequest{}, &resp); err != nil {
		return UserAdRewardGl{}, err
	}
	return resp, nil
}

// ClaimAdReward claims the reward for the rewarded ad adRewardID, after StartAdReward and the ad itself, taking the
// shop item shopItemID, or AdRewardNoShopItem for an ad with none. It returns what was obtained (nothing for an ad
// with no shop item) and the account state it changed.
func (c *Client) ClaimAdReward(ctx context.Context, adRewardID, shopItemID int) (ClaimAdRewardResponse, error) {
	req := claimAdRewardRequest{ShopItemID: shopItemID}

	var resp ClaimAdRewardResponse
	if err := c.Call(ctx, http.MethodPut, adRewardPath(c.userID, adRewardID), req, &resp); err != nil {
		return ClaimAdRewardResponse{}, err
	}
	return resp, nil
}

func adRewardPath(userID string, adRewardID int) string {
	return "user/" + userID + "/ad-reward-gl/" + strconv.Itoa(adRewardID)
}
