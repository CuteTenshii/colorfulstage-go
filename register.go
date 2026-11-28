package colorfulstage

import (
	"context"
	"errors"
	"net/http"
	"strconv"
)

// registrationPlatform is the platform value in the registration body, confirmed from a real capture (the app rejects
// "ios" with an empty-body 400). The device model and OS reuse the spoofed identity set in client.go.
const registrationPlatform = "iOS"

// Registration is a freshly created account. Credential is the credential JWT to put in Config.Credential; UserID is
// the numeric account id.
type Registration struct {
	UserID     string
	Credential string
}

// Register creates a new game account and returns its id and credential. It needs no credential (it produces one),
// only DeviceID, and registers against the build pinned in the library's constants. It hits the live game API, so
// call it deliberately, once, to provision the account.
func (c *Client) Register(ctx context.Context) (Registration, error) {
	if c.cfg.DeviceID == "" {
		return Registration{}, ErrNotConfigured
	}

	req := userAPIRequest{
		Platform:        registrationPlatform,
		DeviceModel:     deviceModel,
		OperatingSystem: operatingSystem,
	}
	var resp userAPIResponse
	if err := c.callSessionless(ctx, http.MethodPost, "user", req, &resp); err != nil {
		return Registration{}, err
	}
	if resp.Credential == "" || resp.UserRegistration.UserID == 0 {
		return Registration{}, errors.New("colorfulstage: registration response carried no credential")
	}

	// The credential is returned as a JWT carrying {credential, userId}; it is used as Config.Credential as-is.
	return Registration{
		UserID:     strconv.FormatInt(resp.UserRegistration.UserID, 10),
		Credential: resp.Credential,
	}, nil
}
