// Package colorfulstage is an unofficial, reverse-engineered client for the Project SEKAI: Colorful Stage! (EN)
// game's private API. It reads players' public profiles by signing in with a game account you register, and keeps
// no global state. It breaks the game's terms of service and can get the account banned, so run it deliberately.
package colorfulstage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/carlmjohnson/requests"
	"github.com/google/uuid"
)

const (
	defaultBaseURL = "https://n-production-game-api.sekai-en.com/api/"
	// appVersion and appHash pin the game build this library targets. The hash is baked into a given App Store binary,
	// so it changes only with a new release, together with the endpoints, crypto, and Unity/device constants here.
	// Bump them as one set per game update; they go in the X-App-Version / X-App-Hash headers.
	appVersion = "6.1.5"
	appHash    = "6509628a-73ca-468f-aed7-25454d94cf34"

	// userAgent mimics the iOS CFNetwork agent for the real app bundle (CFBundleName "ColorfulStage", build 118) on
	// the spoofed OS, so it matches the device identity below. CFNetwork 3896.200.61 / Darwin 27.2.0 are iOS 27.2.
	userAgent = "ColorfulStage/118 CFNetwork/3896.200.61 Darwin/27.2.0"

	octetStream = "application/octet-stream"
	// platformHeader and unityVersionHeader are fixed for the build this client targets.
	platformHeader     = "iOS"
	unityVersionHeader = "2022.3.62f2"
	// deviceModel and operatingSystem are the spoofed device identity in the X-DeviceModel / X-OperatingSystem headers
	// and the registration body. iPhone18,3 is the base iPhone 17.
	deviceModel     = "iPhone18,3"
	operatingSystem = "iOS 27.2"
	// authTriggerType is the auth request's trigger, confirmed from a real client capture.
	authTriggerType = "normal"
)

var (
	// ErrNotConfigured is what every call that needs the account returns, before sending anything, when Config lacks
	// the Credential or DeviceID. GetSystem and GetInformation need neither, and Register needs only DeviceID.
	ErrNotConfigured = errors.New("colorfulstage: no account configured")
	// ErrNotFound means the game answered 404: no such player, live, or other resource the path names.
	ErrNotFound = errors.New("colorfulstage: not found")
	// ErrRateLimited means the game API throttled the request.
	ErrRateLimited = errors.New("colorfulstage: rate limited")
	// ErrMaintenance means the game servers are under maintenance.
	ErrMaintenance = errors.New("colorfulstage: game servers under maintenance")
)

// Config holds the account identity. Credential is the credential JWT (from registration or auth); it carries
// the user id, so there is no separate UserID field. The build, crypto and device are pinned in the library's
// constants and the asset/data versions come from the auth response, so neither is configured here.
type Config struct {
	Credential string
	DeviceID   string
}

// SessionStore caches the signed-in session so it can be shared across processes (for example, several pods behind one
// database). It is optional: a nil store makes the client cache the session in process only. Implementations handle
// their own errors; the client treats the store as a best-effort cache.
type SessionStore interface {
	// Get returns the stored session bytes and true, or false when absent.
	Get(ctx context.Context) ([]byte, bool)
	// Set stores the session bytes for up to ttl.
	Set(ctx context.Context, data []byte, ttl time.Duration)
	// Clear removes the stored session.
	Clear(ctx context.Context)
}

// Client talks to the game API as one game account. It is safe for concurrent use.
type Client struct {
	cfg        Config
	store      SessionStore
	baseURL    string
	credential string // raw credential, decoded from the credential JWT
	userID     string // decoded from the credential JWT

	mu       sync.Mutex // guards the in-process session cache
	local    session
	localExp time.Time
}

// New builds a Client from an account config and an optional SessionStore. With a store the sign-in session is shared
// across processes; pass nil to cache it in process only (fine for a single process or a one-off tool). The credential
// JWT is decoded once into its raw credential and user id.
func New(cfg Config, store SessionStore) *Client {
	raw, uid := parseCredential(cfg.Credential)
	return &Client{cfg: cfg, store: store, baseURL: defaultBaseURL, credential: raw, userID: uid}
}

// configured reports whether the account values needed to sign in are set.
func (c *Client) configured() bool {
	return c.credential != "" && c.userID != "" && c.cfg.DeviceID != ""
}

// baseHeaders builds the common game-API request headers. The session token and the asset/data versions are omitted
// when empty: the auth and registration calls carry no versions (the client has not learned them yet), and only
// authenticated calls send the versions the auth response returned.
func (c *Client) baseHeaders(assetVersion, dataVersion, sessionToken string) map[string]string {
	h := map[string]string{
		"Accept":            octetStream,
		"Content-Type":      octetStream,
		"X-App-Version":     appVersion,
		"X-App-Hash":        appHash,
		"X-Platform":        platformHeader,
		"X-Unity-Version":   unityVersionHeader,
		"X-DeviceModel":     deviceModel,
		"X-OperatingSystem": operatingSystem,
		"X-Request-Id":      uuid.NewString(),
	}
	// GetSystem and GetInformation work on a client with no account, so there may be no install id to send.
	if c.cfg.DeviceID != "" {
		h["X-Install-Id"] = c.cfg.DeviceID
	}
	if assetVersion != "" {
		h["X-Asset-Version"] = assetVersion
	}
	if dataVersion != "" {
		h["X-Data-Version"] = dataVersion
	}
	if sessionToken != "" {
		h["X-Session-Token"] = sessionToken
	}
	return h
}

// Call sends an authenticated request to an arbitrary API path and decodes the MessagePack response into out (nil to
// ignore the body); reqBody, when non-nil, is MessagePack-encrypted as the request body. The server rotates the
// session token on each response, and Call keeps the new one for the next request. It signs in again and retries
// once if the session token is rejected. Typed methods (GetProfile) wrap it; call it directly for endpoints without
// one.
func (c *Client) Call(ctx context.Context, method, path string, reqBody, out any) error {
	if !c.configured() {
		return ErrNotConfigured
	}

	var err error
	for attempt := range 2 {
		var sess session
		sess, err = c.currentSession(ctx)
		if err != nil {
			return err
		}

		builder := requests.URL(c.baseURL + path).Method(method).UserAgent(userAgent)
		for name, value := range c.baseHeaders(sess.AssetVersion, sess.DataVersion, sess.Token) {
			builder = builder.Header(name, value)
		}
		if reqBody != nil {
			var body []byte
			if body, err = packRequest(reqBody); err != nil {
				return err
			}
			builder = builder.BodyBytes(body)
		}

		var buf bytes.Buffer
		respHeaders := http.Header{}
		// Headers are copied before the status check so a rotated token is kept even from an error response.
		err = builder.
			CopyHeaders(respHeaders).
			AddValidator(requests.DefaultValidator).
			ToBytesBuffer(&buf).
			Fetch(ctx)
		if token := respHeaders.Get("X-Session-Token"); token != "" {
			c.rotateSession(ctx, sess, token)
		}
		if err != nil {
			// A token already replaced by rotation is answered with 403, not 401.
			if requests.HasStatusErr(err, http.StatusUnauthorized, http.StatusForbidden) && attempt == 0 {
				c.invalidateSession(ctx)
				continue
			}
			return classify(err)
		}

		if out != nil && buf.Len() > 0 {
			if derr := unpackResponse(buf.Bytes(), out); derr != nil {
				return fmt.Errorf("colorfulstage: decode response: %w", derr)
			}
		}
		return nil
	}
	return fmt.Errorf("colorfulstage: session rejected after renewal: %w", err)
}

// callSessionless sends a request with no session token or asset/data versions and decodes the MessagePack response
// into out (nil to ignore the body). It backs the calls that run before or without a sign-in: registration, auth
// itself, and the public system/information reads.
func (c *Client) callSessionless(ctx context.Context, method, path string, reqBody, out any) error {
	builder := requests.URL(c.baseURL + path).Method(method).UserAgent(userAgent)
	for name, value := range c.baseHeaders("", "", "") {
		builder = builder.Header(name, value)
	}
	if reqBody != nil {
		body, err := packRequest(reqBody)
		if err != nil {
			return err
		}
		builder = builder.BodyBytes(body)
	}

	var buf bytes.Buffer
	if err := builder.ToBytesBuffer(&buf).Fetch(ctx); err != nil {
		return classify(err)
	}
	if out != nil && buf.Len() > 0 {
		if err := unpackResponse(buf.Bytes(), out); err != nil {
			return fmt.Errorf("colorfulstage: decode response: %w", err)
		}
	}
	return nil
}

// classify maps a game-API HTTP failure onto a sentinel error, keeping the original for context. Unknown failures
// pass through unchanged.
func classify(err error) error {
	switch {
	case requests.HasStatusErr(err, http.StatusNotFound):
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	case requests.HasStatusErr(err, http.StatusTooManyRequests):
		return fmt.Errorf("%w: %v", ErrRateLimited, err)
	case requests.HasStatusErr(err, http.StatusServiceUnavailable):
		return fmt.Errorf("%w: %v", ErrMaintenance, err)
	default:
		return err
	}
}
