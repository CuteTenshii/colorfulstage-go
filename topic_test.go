package colorfulstage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// clientReadTopicBody is the encrypted body the real game client sent to read a topic: an empty plaintext.
const clientReadTopicBody = "6c4d284a2db6ee40d937a00e5bb80e74"

func TestReadTopicSendsClientBodyAndDecodes(t *testing.T) {
	var gotPath, gotToken string
	var gotBody []byte

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	mux.HandleFunc("PUT /user/{id}/topic/{topic}", func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = raw
		reply(t, w, map[string]any{"updatedResources": map[string]any{
			"now": int64(1795993748394),
			"unreadUserTopics": []map[string]any{
				{"userId": int64(100000000000001), "topicId": 50025, "topicStatus": "unread"},
			},
		}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL+"/", testConfig())

	got, err := c.ReadTopic(context.Background(), 50024)
	if err != nil {
		t.Fatalf("ReadTopic: %v", err)
	}
	if gotPath != "/user/100000000000001/topic/50024" {
		t.Errorf("path = %q, want the topic under the signed-in account", gotPath)
	}
	if gotToken != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", gotToken)
	}
	if want := mustDecodeHex(t, clientReadTopicBody); !bytes.Equal(gotBody, want) {
		t.Errorf("body = %x, want the captured client body %x", gotBody, want)
	}
	want := ReadTopicResponse{UpdatedResources: HomeUpdatedResources{
		Now:              1795993748394,
		UnreadUserTopics: []UserTopic{{UserID: 100000000000001, TopicID: 50025, TopicStatus: "unread"}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestReadTopicNeedsAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	if _, err := c.ReadTopic(context.Background(), 50024); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("err = %v, want ErrNotConfigured", err)
	}
}
