package colorfulstage

import (
	"testing"

	"github.com/vmihailenco/msgpack/v5"
)

type authBody struct {
	Credential string `msgpack:"credential"`
	DeviceID   string `msgpack:"deviceId"`
	Trigger    string `msgpack:"authTriggerType"`
}

// The server reads request objects as string-keyed maps. Decoding a packed body
// as a generic map confirms the struct tags are the on-the-wire keys, regardless
// of the Go type that produced it.
func TestPackRequestEncodesStringKeyedMap(t *testing.T) {
	body, err := packRequest(authBody{Credential: "abc", DeviceID: "dev-1", Trigger: "login"})
	if err != nil {
		t.Fatalf("packRequest: %v", err)
	}

	raw, err := decryptBody(body)
	if err != nil {
		t.Fatalf("decryptBody: %v", err)
	}

	var m map[string]any
	if err := msgpack.Unmarshal(raw, &m); err != nil {
		t.Fatalf("body is not a string-keyed map: %v", err)
	}

	want := map[string]string{"credential": "abc", "deviceId": "dev-1", "authTriggerType": "login"}
	if len(m) != len(want) {
		t.Fatalf("keys = %v, want %v", m, want)
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("key %q = %v, want %q", k, m[k], v)
		}
	}
}

func TestUnpackResponseRejectsBadBody(t *testing.T) {
	var out authBody
	if err := unpackResponse([]byte{1, 2, 3}, &out); err != ErrInvalidCiphertext {
		t.Errorf("err = %v, want ErrInvalidCiphertext", err)
	}
}
