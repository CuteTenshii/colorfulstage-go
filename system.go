package colorfulstage

import (
	"context"
	"net/http"
)

// GetSystem fetches the server's maintenance state and the app builds it accepts, with each build's asset version.
// It needs no account: it works on a client built with an empty Config, and never signs in.
func (c *Client) GetSystem(ctx context.Context) (SystemResponse, error) {
	var resp SystemResponse
	if err := c.callSessionless(ctx, http.MethodGet, "system", nil, &resp); err != nil {
		return SystemResponse{}, err
	}
	return resp, nil
}

// GetInformation fetches every in-game notice the server lists, including expired and not-yet-started ones; filter
// on StartAt/EndAt to get the live set. It needs no account: it works on a client built with an empty Config, and
// never signs in.
func (c *Client) GetInformation(ctx context.Context) (InformationResponse, error) {
	var resp InformationResponse
	if err := c.callSessionless(ctx, http.MethodGet, "information", nil, &resp); err != nil {
		return InformationResponse{}, err
	}
	return resp, nil
}
