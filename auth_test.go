package colorfulstage

import "testing"

// Known-answer vector produced independently (Python) with the same HS256 secret,
// for a synthetic account. Pins the credential JWT's header/payload formatting and
// signature against an outside implementation.
func TestCredentialJWTMatchesVector(t *testing.T) {
	const (
		cred = "11111111-2222-3333-4444-555555555555"
		uid  = "100000000000001"
		want = "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9." +
			"eyJjcmVkZW50aWFsIjoiMTExMTExMTEtMjIyMi0zMzMzLTQ0NDQtNTU1NTU1NTU1NTU1IiwidXNlcklkIjoiMTAwMDAwMDAwMDAwMDAxIn0." +
			"Ecw7bBa1ju7T-87ZcurEXdgnoBtUmQ_Bz6k-gY5foZQ"
	)

	got, err := credentialJWT(cred, uid)
	if err != nil {
		t.Fatalf("credentialJWT: %v", err)
	}
	if got != want {
		t.Errorf("JWT =\n %s\nwant\n %s", got, want)
	}
}

// parseCredential must recover both claims from the credential JWT; the test
// vector above decodes to this credential and user id.
func TestParseCredential(t *testing.T) {
	const jwt = "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9." +
		"eyJjcmVkZW50aWFsIjoiMTExMTExMTEtMjIyMi0zMzMzLTQ0NDQtNTU1NTU1NTU1NTU1IiwidXNlcklkIjoiMTAwMDAwMDAwMDAwMDAxIn0." +
		"Ecw7bBa1ju7T-87ZcurEXdgnoBtUmQ_Bz6k-gY5foZQ"

	cred, uid := parseCredential(jwt)
	if cred != "11111111-2222-3333-4444-555555555555" {
		t.Errorf("credential = %q", cred)
	}
	if uid != "100000000000001" {
		t.Errorf("userID = %q", uid)
	}
	if c, u := parseCredential("not-a-jwt"); c != "" || u != "" {
		t.Errorf("non-JWT = (%q, %q), want empty", c, u)
	}
}
