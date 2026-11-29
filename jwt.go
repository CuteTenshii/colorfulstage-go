package colorfulstage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
)

// credentialJWTSecret is the HS256 game-client key for the credential JWT; it ships as a literal and gates nothing.
//
//nolint:gosec // G101: a key shipped in the game client, not a real credential.
const credentialJWTSecret = "DiP69EEp2O73eNY6kh8em1JzOcouhg3l4uQy7n8T5cQ52RVPb1IgzN1sjnM3J37E"

// credentialClaims is the payload of the credential JWT: the raw credential and the account's user id.
type credentialClaims struct {
	Credential string `json:"credential"`
	UserID     string `json:"userId"`
}

// credentialJWT wraps the raw credential and user id in the HS256 JWT the auth endpoint expects as its `credential`
// field, the way the client does.
func credentialJWT(credential, userID string) (string, error) {
	payload, err := json.Marshal(credentialClaims{Credential: credential, UserID: userID})
	if err != nil {
		return "", err
	}

	return signJWT(payload), nil
}

// signJWT wraps a JSON payload in an HS256 JWT signed with the client's shipped secret, the way the client signs
// every JWT it sends. The header is emitted verbatim so the key order (typ, alg) matches exactly.
func signJWT(payload []byte) string {
	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString([]byte(`{"typ":"JWT","alg":"HS256"}`)) + "." + enc.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(credentialJWTSecret))
	mac.Write([]byte(signingInput))
	return signingInput + "." + enc.EncodeToString(mac.Sum(nil))
}

// parseCredential reads the raw credential and user id out of a credential JWT's payload. Returns empty strings for
// anything that is not a well-formed credential JWT, which leaves the client unconfigured.
func parseCredential(token string) (credential, userID string) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ""
	}
	var p credentialClaims
	if json.Unmarshal(payload, &p) != nil {
		return "", ""
	}
	return p.Credential, p.UserID
}
