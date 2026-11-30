package colorfulstage

import (
	"bytes"
	"context"
	"reflect"
	"testing"
)

// clientReadTopicBody is the encrypted body the real game client sent to read a topic: an empty plaintext.
const clientReadTopicBody = "6c4d284a2db6ee40d937a00e5bb80e74"

func TestReadTopicSendsClientBodyAndDecodes(t *testing.T) {
	c, got := serveSignedIn(t, map[string]any{"updatedResources": map[string]any{
		"now": int64(1795993748394),
		"unreadUserTopics": []map[string]any{
			{"userId": int64(100000000000001), "topicId": 50025, "topicStatus": "unread"},
		},
	}}, "PUT /user/{id}/topic/{topic}")

	resp, err := c.ReadTopic(context.Background(), 50024)
	if err != nil {
		t.Fatalf("ReadTopic: %v", err)
	}
	if got.uri != "/user/100000000000001/topic/50024" {
		t.Errorf("path = %q, want the topic under the signed-in account", got.uri)
	}
	if want := mustDecodeHex(t, clientReadTopicBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
	want := ReadTopicResponse{UpdatedResources: HomeUpdatedResources{
		Now:              1795993748394,
		UnreadUserTopics: []UserTopic{{UserID: 100000000000001, TopicID: 50025, TopicStatus: "unread"}},
	}}
	if !reflect.DeepEqual(resp, want) {
		t.Errorf("response = %+v, want %+v", resp, want)
	}
}
