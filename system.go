package colorfulstage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// TargetAppVersion is the game version the client reports to the server. Compare it with
// SystemResponse.CurrentVersion to see whether the library is out of date.
const TargetAppVersion = appVersion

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

// CurrentVersion returns the newest app build the server accepts in its own environment. It returns an error when none
// is available.
func (r SystemResponse) CurrentVersion() (AppVersion, error) {
	var current AppVersion
	var currentParts []int
	for _, v := range r.AppVersions {
		if v.SystemProfile != r.Profile || v.AppVersionStatus != "available" {
			continue
		}
		parts, err := parseVersion(v.AppVersion)
		if err != nil {
			return AppVersion{}, err
		}
		if slices.Compare(parts, currentParts) > 0 {
			current, currentParts = v, parts
		}
	}
	if currentParts == nil {
		return AppVersion{}, errors.New("colorfulstage: the server lists no available app version")
	}
	return current, nil
}

func parseVersion(version string) ([]int, error) {
	fields := strings.Split(version, ".")
	parts := make([]int, len(fields))
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("colorfulstage: parse app version %q: %w", version, err)
		}
		parts[i] = n
	}
	return parts, nil
}
