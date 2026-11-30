package colorfulstage

import (
	"bytes"
	"context"
	"testing"
)

const (
	// clientOwnMySekaiBody is the encrypted body the real game client sent on entering its own MySEKAI.
	clientOwnMySekaiBody = "6da18d739fcd34498edc567b11a598e55911dfa00ee6ef4465622492ba2dd229"
	// capturedLoginStatusResponse is the server's encrypted answer to it: an empty map.
	capturedLoginStatusResponse = "1f45c1e0af37e97536213c85762e08a3"
)

func TestSetLoginStatusSendsClientBody(t *testing.T) {
	c, got := serveSignedIn(t, mustDecodeHex(t, capturedLoginStatusResponse), "PUT /user/{id}/login-status")

	if err := c.SetLoginStatus(context.Background(), LoginStatusOwnMySekai); err != nil {
		t.Fatalf("SetLoginStatus: %v", err)
	}
	if got.uri != "/user/100000000000001/login-status" {
		t.Errorf("path = %q, want the signed-in account's login status", got.uri)
	}
	if want := mustDecodeHex(t, clientOwnMySekaiBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
}
