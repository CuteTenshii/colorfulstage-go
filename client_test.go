package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// TestCallsNeedAccount checks every account call against a config missing either value it needs. The client points
// at an unreachable address, so a call that skipped the check would fail with a network error instead.
func TestCallsNeedAccount(t *testing.T) {
	calls := map[string]func(context.Context, *Client) error{
		"Call": func(ctx context.Context, c *Client) error {
			return c.Call(ctx, http.MethodGet, "system", nil, nil)
		},
		"GetProfile": func(ctx context.Context, c *Client) error {
			_, err := c.GetProfile(ctx, "100000000000002")
			return err
		},
		"GetSuite": func(ctx context.Context, c *Client) error {
			_, err := c.GetSuite(ctx)
			return err
		},
		"HomeRefresh": func(ctx context.Context, c *Client) error {
			_, err := c.HomeRefresh(ctx)
			return err
		},
		"GetInvitations": func(ctx context.Context, c *Client) error {
			_, err := c.GetInvitations(ctx)
			return err
		},
		"GetAgeInfo": func(ctx context.Context, c *Client) error {
			_, err := c.GetAgeInfo(ctx)
			return err
		},
		"GetPresentHistory": func(ctx context.Context, c *Client) error {
			_, err := c.GetPresentHistory(ctx)
			return err
		},
		"ClaimPresents": func(ctx context.Context, c *Client) error {
			_, err := c.ClaimPresents(ctx, "p-1")
			return err
		},
		"GetModuleMaintenance": func(ctx context.Context, c *Client) error {
			_, err := c.GetModuleMaintenance(ctx, ModuleMySekai)
			return err
		},
		"ReportDeviceIntegrity": func(ctx context.Context, c *Client) error {
			return c.ReportDeviceIntegrity(ctx)
		},
		"SetLoginStatus": func(ctx context.Context, c *Client) error {
			return c.SetLoginStatus(ctx, LoginStatusOwnMySekai)
		},
		"ReadTopic": func(ctx context.Context, c *Client) error {
			_, err := c.ReadTopic(ctx, 50024)
			return err
		},
		"SetProfileHonors": func(ctx context.Context, c *Client) error {
			_, err := c.SetProfileHonors(ctx)
			return err
		},
		"StartAdReward": func(ctx context.Context, c *Client) error {
			_, err := c.StartAdReward(ctx, 6)
			return err
		},
		"ClaimAdReward": func(ctx context.Context, c *Client) error {
			_, err := c.ClaimAdReward(ctx, 6, 10981)
			return err
		},
		"SendFriendRequest": func(ctx context.Context, c *Client) error {
			_, err := c.SendFriendRequest(ctx, 1, "", FriendRequestLocationIDSearch)
			return err
		},
		"CancelFriendRequest": func(ctx context.Context, c *Client) error {
			_, err := c.CancelFriendRequest(ctx, 1)
			return err
		},
		"AcceptFriendRequest": func(ctx context.Context, c *Client) error {
			_, err := c.AcceptFriendRequest(ctx, 1)
			return err
		},
		"BlockUser": func(ctx context.Context, c *Client) error {
			_, err := c.BlockUser(ctx, 1)
			return err
		},
		"UnblockUser": func(ctx context.Context, c *Client) error {
			_, err := c.UnblockUser(ctx, 1)
			return err
		},
	}
	noCredential, noDevice := testConfig(), testConfig()
	noCredential.Credential = ""
	noDevice.DeviceID = ""
	configs := map[string]Config{"no credential": noCredential, "no device id": noDevice}

	for name, call := range calls {
		for configName, cfg := range configs {
			t.Run(name+"/"+configName, func(t *testing.T) {
				c := newTestClient(t, "http://127.0.0.1:0/", cfg)
				if err := call(context.Background(), c); !errors.Is(err, ErrNotConfigured) {
					t.Errorf("err = %v, want ErrNotConfigured", err)
				}
			})
		}
	}
}
