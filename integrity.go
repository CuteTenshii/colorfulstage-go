package colorfulstage

import (
	"context"
	"encoding/json"
	"net/http"
)

// integrityReportPath is the route the client posts its device-integrity report to, under user/{selfId}/. The server
// names it with a fixed UUID: any other UUID is answered with 404.
const integrityReportPath = "a0030f53-41e9-4b52-a8a4-993b807d5869"

// ReportDeviceIntegrity sends the device-integrity report the game client posts, stating a clean device: no jailbreak,
// root, emulator, debugger, overlay or GameGuardian. The server answers it with an empty 200. Returns
// ErrNotConfigured when the service account is unset.
func (c *Client) ReportDeviceIntegrity(ctx context.Context) error {
	payload, err := json.Marshal(integrityClaims{})
	if err != nil {
		return err
	}
	req := integrityReportRequest{Param: signJWT(payload)}
	return c.Call(ctx, http.MethodPost, "user/"+c.userID+"/"+integrityReportPath, req, nil)
}
