// Package colorfulstage is an unofficial, reverse-engineered client for the Project SEKAI: Colorful Stage! (EN)
// game's private API. It reads players' public profiles by signing in with a game account you register, and keeps
// no global state. It breaks the game's terms of service and can get the account banned, so run it deliberately.
package colorfulstage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"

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
func (c *Client) baseHeaders(assetVersion, dataVersion, sessionToken string) http.Header {
	h := http.Header{}
	h.Set("User-Agent", userAgent)
	h.Set("Accept", octetStream)
	h.Set("Content-Type", octetStream)
	h.Set("X-App-Version", appVersion)
	h.Set("X-App-Hash", appHash)
	h.Set("X-Platform", platformHeader)
	h.Set("X-Unity-Version", unityVersionHeader)
	h.Set("X-DeviceModel", deviceModel)
	h.Set("X-OperatingSystem", operatingSystem)
	h.Set("X-Request-Id", uuid.NewString())
	// GetSystem and GetInformation work on a client with no account, so there may be no install id to send.
	if c.cfg.DeviceID != "" {
		h.Set("X-Install-Id", c.cfg.DeviceID)
	}
	if assetVersion != "" {
		h.Set("X-Asset-Version", assetVersion)
	}
	if dataVersion != "" {
		h.Set("X-Data-Version", dataVersion)
	}
	if sessionToken != "" {
		h.Set("X-Session-Token", sessionToken)
	}
	return h
}

// StatusError is the error for a game-API response outside 2xx. For 404, 429 and 503 it unwraps to ErrNotFound,
// ErrRateLimited or ErrMaintenance, so errors.Is matches the sentinel and errors.As still finds the status.
type StatusError struct {
	Method     string
	Path       string
	StatusCode int
}

func (e *StatusError) Error() string {
	if sentinel := e.Unwrap(); sentinel != nil {
		return fmt.Sprintf("%v (%s %s: status %d)", sentinel, e.Method, e.Path, e.StatusCode)
	}
	return fmt.Sprintf("colorfulstage: %s %s: unexpected status %d %s",
		e.Method, e.Path, e.StatusCode, http.StatusText(e.StatusCode))
}

// Unwrap returns the sentinel error for the status code, or nil when it has none.
func (e *StatusError) Unwrap() error {
	switch e.StatusCode {
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	case http.StatusServiceUnavailable:
		return ErrMaintenance
	default:
		return nil
	}
}

// hasStatus reports whether err is a *StatusError with one of the given codes.
func hasStatus(err error, codes ...int) bool {
	var se *StatusError
	return errors.As(err, &se) && slices.Contains(codes, se.StatusCode)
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
	err := c.callWithSession(ctx, method, path, reqBody, out)
	// A token already replaced by rotation is answered with 403, not 401.
	if hasStatus(err, http.StatusUnauthorized, http.StatusForbidden) {
		c.invalidateSession(ctx)
		err = c.callWithSession(ctx, method, path, reqBody, out)
	}
	return err
}

// callWithSession makes one authenticated attempt, keeping the rotated session token even from an error response.
func (c *Client) callWithSession(ctx context.Context, method, path string, reqBody, out any) error {
	sess, err := c.currentSession(ctx)
	if err != nil {
		return err
	}
	respHeaders, err := c.send(ctx, method, path,
		c.baseHeaders(sess.AssetVersion, sess.DataVersion, sess.Token), reqBody, out)
	if token := respHeaders.Get("X-Session-Token"); token != "" {
		c.rotateSession(ctx, sess, token)
	}
	return err
}

// callSessionless sends a request with no session token or asset/data versions and decodes the MessagePack response
// into out (nil to ignore the body). It backs the calls that run before or without a sign-in: registration, auth
// itself, and the public system/information reads.
func (c *Client) callSessionless(ctx context.Context, method, path string, reqBody, out any) error {
	_, err := c.send(ctx, method, path, c.baseHeaders("", "", ""), reqBody, out)
	return err
}

// send performs one request and decodes the MessagePack response into out (nil, or an empty body, skips decoding). It
// returns the response headers even with a non-2xx status, which is a *StatusError; they are nil only when no response
// arrived.
func (c *Client) send(
	ctx context.Context, method, path string, headers http.Header, reqBody, out any,
) (http.Header, error) {
	var body io.Reader
	if reqBody != nil {
		packed, err := packRequest(reqBody)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(packed)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("colorfulstage: build request: %w", err)
	}
	req.Header = headers

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("colorfulstage: %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	// Read before the status check so an error body is drained too and the connection can be reused.
	respBody, err := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return resp.Header, &StatusError{Method: method, Path: path, StatusCode: resp.StatusCode}
	}
	if err != nil {
		return resp.Header, fmt.Errorf("colorfulstage: %s %s: read response: %w", method, path, err)
	}
	if out == nil || len(respBody) == 0 {
		return resp.Header, nil
	}
	if err := unpackResponse(respBody, out); err != nil {
		return resp.Header, fmt.Errorf("colorfulstage: decode response: %w", err)
	}
	return resp.Header, nil
}
