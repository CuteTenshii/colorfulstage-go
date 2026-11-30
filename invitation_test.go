package colorfulstage

import (
	"context"
	"testing"
)

func TestGetInvitationsRequestsOwnID(t *testing.T) {
	c, got := serveSignedIn(t, map[string]any{}, "GET /user/{id}/invitation")

	if _, err := c.GetInvitations(context.Background()); err != nil {
		t.Fatalf("GetInvitations: %v", err)
	}
	if got.uri != "/user/100000000000001/invitation" {
		t.Errorf("path = %q, want the signed-in account's id", got.uri)
	}
}
