package colorfulstage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// sessionTTL caps how long a cached session is reused. The real token lifetime is unconfirmed, so this stays
// conservative; a rejected token re-auths early anyway.
const sessionTTL = 30 * time.Minute

// session is the cached sign-in state. The asset and data versions come from the auth response.
type session struct {
	Token        string `json:"token"`
	AssetVersion string `json:"assetVersion"`
	DataVersion  string `json:"dataVersion"`
}

// currentSession returns a valid session, signing in when the cache is empty. It holds c.mu across the sign-in so
// concurrent callers in the same process reuse one session; a SessionStore, when set, shares it across processes
// (best-effort).
func (c *Client) currentSession(ctx context.Context) (session, error) {
	if !c.configured() {
		return session{}, ErrNotConfigured
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.local.Token != "" && time.Now().Before(c.localExp) {
		return c.local, nil
	}
	if c.store != nil {
		if raw, ok := c.store.Get(ctx); ok {
			var s session
			if json.Unmarshal(raw, &s) == nil && s.Token != "" {
				c.cacheLocal(s)
				return s, nil
			}
		}
	}

	s, err := c.authenticate(ctx)
	if err != nil {
		return session{}, err
	}
	c.cacheLocal(s)
	c.saveToStore(ctx, s)
	return s, nil
}

// rotateSession replaces the session token that sent was signed with by the one the server returned. It does
// nothing when the cache has moved on from sent (another call rotated or re-authenticated first), so an older
// response never overwrites a newer token.
func (c *Client) rotateSession(ctx context.Context, sent session, token string) {
	if token == sent.Token {
		return
	}
	next := sent
	next.Token = token

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.local.Token != sent.Token {
		return
	}
	c.cacheLocal(next)
	c.saveToStore(ctx, next)
}

// cacheLocal records the session in the in-process cache with its expiry. The caller holds c.mu.
func (c *Client) cacheLocal(s session) {
	c.local = s
	c.localExp = time.Now().Add(sessionTTL)
}

// saveToStore shares the session through the SessionStore, when one is set. The caller holds c.mu.
func (c *Client) saveToStore(ctx context.Context, s session) {
	if c.store == nil {
		return
	}
	if raw, err := json.Marshal(s); err == nil {
		c.store.Set(ctx, raw, sessionTTL)
	}
}

// authenticate signs the service account in and returns the session. It does not cache; the caller stores it.
func (c *Client) authenticate(ctx context.Context) (session, error) {
	credential, err := credentialJWT(c.credential, c.userID)
	if err != nil {
		return session{}, err
	}

	req := userAuthRequest{
		Credential: credential,
		DeviceID:   c.cfg.DeviceID,
		Trigger:    authTriggerType,
	}
	// Auth carries no asset/data versions: it is where the client learns them.
	var resp userAuthResponse
	if err := c.callSessionless(ctx, http.MethodPut, "user/"+c.userID+"/auth", req, &resp); err != nil {
		return session{}, fmt.Errorf("colorfulstage: auth: %w", err)
	}
	if resp.SessionToken == "" {
		return session{}, errors.New("colorfulstage: auth response carried no session token")
	}

	return session{
		Token:        resp.SessionToken,
		AssetVersion: resp.AssetVersion,
		DataVersion:  resp.DataVersion,
	}, nil
}

// invalidateSession drops the cached session so the next call signs in again.
func (c *Client) invalidateSession(ctx context.Context) {
	c.mu.Lock()
	c.local = session{}
	c.localExp = time.Time{}
	c.mu.Unlock()
	if c.store != nil {
		c.store.Clear(ctx)
	}
}
