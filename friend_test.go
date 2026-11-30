package colorfulstage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// clientSendFriendRequestBody is the encrypted body the real game client sent to POST user/{selfId}/friend/{id}.
const clientSendFriendRequestBody = "158292b9a6885acd78398d76c612c9241a279a095c870853bbf2aabd25c1a008" +
	"0a7fe3be950903d578fceb86bbc7b6202728b89a5173dc627b0afebcd5501631" +
	"492e28e1c3eaed0e688dbf797f338536"

type friendCapture struct {
	method, uri, token string
	body               []byte
}

// serveFriend fakes sign-in plus the user/{id}/friend/{opponentId} and user/{id}/block/{opponentId} calls,
// recording the request into got.
func serveFriend(t *testing.T, got *friendCapture) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /user/{id}/auth", func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, userAuthResponse{SessionToken: "sess-1", AssetVersion: "a", DataVersion: "d"})
	})
	handle := func(w http.ResponseWriter, r *http.Request) {
		got.method = r.Method
		got.uri = r.URL.RequestURI()
		got.token = r.Header.Get("X-Session-Token")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		got.body = raw
		reply(t, w, map[string]any{"updatedResources": map[string]any{
			"now": int64(1796001622734),
			"userFriends": []map[string]any{{
				"opponentUserId":   int64(750006379426656260),
				"message":          "hello",
				"friendStatus":     "friend",
				"isFavorite":       false,
				"requestExpiredAt": int64(1783512577072),
				"approvedAt":       int64(1782908230433),
				"userLoginStatus": map[string]any{
					"loginStatus": "online", "loginStatusUpdatedAt": int64(1796001476323),
				},
			}},
			"userBlocks": []map[string]any{{
				"opponentUserId":            int64(820678323033358338),
				"blockStatus":               "standard_block",
				"opponentUserFriendProfile": map[string]any{"name": "blocked"},
			}},
		}})
	}
	mux.HandleFunc("/user/{id}/friend/{opponent}", handle)
	mux.HandleFunc("/user/{id}/block/{opponent}", handle)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL+"/", testConfig())
}

func TestSendFriendRequestSendsClientBody(t *testing.T) {
	var got friendCapture
	c := serveFriend(t, &got)

	resp, err := c.SendFriendRequest(context.Background(), 820678323033358338,
		"Hi there! Nice to meet you!", FriendRequestLocationIDSearch)
	if err != nil {
		t.Fatalf("SendFriendRequest: %v", err)
	}
	friends := resp.UpdatedResources.UserFriends
	if len(friends) != 1 || friends[0].OpponentUserID != 750006379426656260 {
		t.Fatalf("friends = %+v, want the reply's friend list", friends)
	}
	status := friends[0].UserLoginStatus
	if status.LoginStatus != "online" || status.LoginStatusUpdatedAt == nil ||
		*status.LoginStatusUpdatedAt != 1796001476323 {
		t.Errorf("login status = %+v, want online since 1796001476323", status)
	}
	if got.method != http.MethodPost {
		t.Errorf("method = %s, want POST", got.method)
	}
	if got.uri != "/user/100000000000001/friend/820678323033358338" {
		t.Errorf("URI = %q, want the signed-in account's friend path for the opponent", got.uri)
	}
	if got.token != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", got.token)
	}
	if want := mustDecodeHex(t, clientSendFriendRequestBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
}

func TestCancelFriendRequestDecodesFriendList(t *testing.T) {
	var got friendCapture
	c := serveFriend(t, &got)

	resp, err := c.CancelFriendRequest(context.Background(), 820678323033358338)
	if err != nil {
		t.Fatalf("CancelFriendRequest: %v", err)
	}
	if got.method != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", got.method)
	}
	if want := "/user/100000000000001/friend/820678323033358338?type=cancel_friend_request"; got.uri != want {
		t.Errorf("URI = %q, want %q", got.uri, want)
	}
	if len(got.body) != 0 {
		t.Errorf("body = %x, want none", got.body)
	}

	friends := resp.UpdatedResources.UserFriends
	if len(friends) != 1 {
		t.Fatalf("friends = %+v, want the one remaining friend", friends)
	}
	f := friends[0]
	if f.OpponentUserID != 750006379426656260 || f.FriendStatus != "friend" {
		t.Errorf("friend = %+v, want the reply's accepted friend", f)
	}
	if f.ApprovedAt == nil || *f.ApprovedAt != 1782908230433 {
		t.Errorf("approvedAt = %v, want 1782908230433", f.ApprovedAt)
	}
}

func TestFriendCallsNeedAccount(t *testing.T) {
	c := newTestClient(t, "http://127.0.0.1:0/", Config{})
	_, err := c.SendFriendRequest(context.Background(), 1, "", FriendRequestLocationIDSearch)
	if !errors.Is(err, ErrNotConfigured) {
		t.Errorf("SendFriendRequest err = %v, want ErrNotConfigured", err)
	}
	if _, err := c.CancelFriendRequest(context.Background(), 1); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("CancelFriendRequest err = %v, want ErrNotConfigured", err)
	}
	if _, err := c.AcceptFriendRequest(context.Background(), 1); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("AcceptFriendRequest err = %v, want ErrNotConfigured", err)
	}
	if _, err := c.BlockUser(context.Background(), 1); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("BlockUser err = %v, want ErrNotConfigured", err)
	}
	if _, err := c.UnblockUser(context.Background(), 1); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("UnblockUser err = %v, want ErrNotConfigured", err)
	}
}

// clientAcceptFriendRequestBody is the encrypted body the real game client sent to PUT user/{selfId}/friend/{id}:
// an empty plaintext, so one block of padding.
const clientAcceptFriendRequestBody = "6c4d284a2db6ee40d937a00e5bb80e74"

func TestAcceptFriendRequestSendsClientBody(t *testing.T) {
	var got friendCapture
	c := serveFriend(t, &got)

	resp, err := c.AcceptFriendRequest(context.Background(), 820678323033358338)
	if err != nil {
		t.Fatalf("AcceptFriendRequest: %v", err)
	}
	if friends := resp.UpdatedResources.UserFriends; len(friends) != 1 || friends[0].FriendStatus != "friend" {
		t.Errorf("friends = %+v, want the reply's friend list", friends)
	}
	if got.method != http.MethodPut {
		t.Errorf("method = %s, want PUT", got.method)
	}
	if got.uri != "/user/100000000000001/friend/820678323033358338" {
		t.Errorf("URI = %q, want the signed-in account's friend path for the opponent", got.uri)
	}
	if want := mustDecodeHex(t, clientAcceptFriendRequestBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
}

// clientBlockPlaintext is the plaintext layout of a captured client POST user/{selfId}/block/{id}, with the test
// account's id in place of the captured one: a two-key map holding both ids as uint64 (0xcf).
const clientBlockPlaintext = "82a6757365724964cf00005af3107a4001" +
	"ae6f70706f6e656e74557365724964cf0b63a2962f444002"

func TestBlockUserSendsClientBody(t *testing.T) {
	var got friendCapture
	c := serveFriend(t, &got)

	resp, err := c.BlockUser(context.Background(), 820678323033358338)
	if err != nil {
		t.Fatalf("BlockUser: %v", err)
	}
	if got.method != http.MethodPost {
		t.Errorf("method = %s, want POST", got.method)
	}
	if got.uri != "/user/100000000000001/block/820678323033358338" {
		t.Errorf("URI = %q, want the signed-in account's block path for the opponent", got.uri)
	}
	if got.token != "sess-1" {
		t.Errorf("X-Session-Token = %q, want the auth session token", got.token)
	}
	plain, err := decryptBody(got.body)
	if err != nil {
		t.Fatalf("decrypt body: %v", err)
	}
	if want := mustDecodeHex(t, clientBlockPlaintext); !bytes.Equal(plain, want) {
		t.Errorf("body = %x, want the client's layout %x", plain, want)
	}

	blocks := resp.UpdatedResources.UserBlocks
	if len(blocks) != 1 {
		t.Fatalf("blocks = %+v, want the reply's one block", blocks)
	}
	b := blocks[0]
	if b.OpponentUserID != 820678323033358338 || b.BlockStatus != "standard_block" ||
		b.OpponentUserFriendProfile.Name != "blocked" {
		t.Errorf("block = %+v, want the reply's blocked player", b)
	}
}

func TestUnblockUserSendsNoBody(t *testing.T) {
	var got friendCapture
	c := serveFriend(t, &got)

	resp, err := c.UnblockUser(context.Background(), 820678323033358338)
	if err != nil {
		t.Fatalf("UnblockUser: %v", err)
	}
	if got.method != http.MethodDelete {
		t.Errorf("method = %s, want DELETE", got.method)
	}
	if got.uri != "/user/100000000000001/block/820678323033358338" {
		t.Errorf("URI = %q, want the signed-in account's block path for the opponent", got.uri)
	}
	if len(got.body) != 0 {
		t.Errorf("body = %x, want none", got.body)
	}
	if len(resp.UpdatedResources.UserBlocks) != 1 {
		t.Errorf("blocks = %+v, want the reply's block list", resp.UpdatedResources.UserBlocks)
	}
}
