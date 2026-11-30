package colorfulstage

import (
	"bytes"
	"context"
	"testing"
)

// Encrypted bodies the real game client sent to PUT user/{selfId}/profile-honor.
const (
	clientClearProfileHonorsBody = "baf9b3aaeff36c090c584d471ab8cf044ee5acb5746cb8c72c8e04189390a1b2"
	clientSetProfileHonorBody    = "dc3ad0459518f0911dfa2cb22f6b5dbf01da9b922b79b6c44d5d1a35440186bf" +
		"e8244f6e4dc541c87989b3d1aaee813ab702739e90bab8131cd545e8019a7de6" +
		"cab569e9457bba12f07ea577d9831e123bb88bb9dc37a9636530653f62ed6f0b" +
		"95a90aac0b8540bc25dc27726f4011ca"
)

// serveProfileHonor fakes PUT user/{id}/profile-honor, answering with a base account state.
func serveProfileHonor(t *testing.T) (*Client, *capturedRequest) {
	t.Helper()
	return serveSignedIn(t, map[string]any{"updatedResources": map[string]any{
		"now": int64(1795999046480),
		"userBeginnerMissionV2s": []map[string]any{
			{"beginnerMissionV2Id": 1, "progress": 7, "isNewAchieved": false},
		},
	}}, "PUT /user/{id}/profile-honor")
}

func TestSetProfileHonorsSendsClientBody(t *testing.T) {
	c, got := serveProfileHonor(t)

	resp, err := c.SetProfileHonors(context.Background(), ProfileHonor{
		Seq: 1, ProfileHonorType: "normal", HonorID: 532, BondsHonorViewType: "none", HonorLevel: 1,
	})
	if err != nil {
		t.Fatalf("SetProfileHonors: %v", err)
	}
	if got.uri != "/user/100000000000001/profile-honor" {
		t.Errorf("path = %q, want the signed-in account's profile honors", got.uri)
	}
	if want := mustDecodeHex(t, clientSetProfileHonorBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
	if resp.UpdatedResources.Now != 1795999046480 || len(resp.UpdatedResources.UserBeginnerMissionV2s) != 1 {
		t.Errorf("updated resources = %+v, want the reply's base state", resp.UpdatedResources)
	}
}

func TestSetProfileHonorsWithNoneSendsEmptyList(t *testing.T) {
	c, got := serveProfileHonor(t)

	if _, err := c.SetProfileHonors(context.Background()); err != nil {
		t.Fatalf("SetProfileHonors: %v", err)
	}
	if want := mustDecodeHex(t, clientClearProfileHonorsBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
}
