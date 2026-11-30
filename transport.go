package colorfulstage

import (
	"strconv"

	"github.com/vmihailenco/msgpack/v5"
)

// packRequest marshals v to MessagePack and encrypts it into a request body. The game encodes request objects as
// string-keyed maps, which is vmihailenco's default struct encoding, so model fields carry `msgpack:"name"` tags
// naming the server's keys.
func packRequest(v any) ([]byte, error) {
	raw, err := msgpack.Marshal(v)
	if err != nil {
		return nil, err
	}
	return encryptBody(raw)
}

// unpackResponse decrypts a response body and unmarshals the MessagePack into v.
func unpackResponse(body []byte, v any) error {
	raw, err := decryptBody(body)
	if err != nil {
		return err
	}
	return msgpack.Unmarshal(raw, v)
}

// wireUserID is a decimal player id that encodes as a MessagePack uint64 (0xcf), the form the client sends in bodies.
type wireUserID string

// EncodeMsgpack implements msgpack.CustomEncoder.
func (id wireUserID) EncodeMsgpack(enc *msgpack.Encoder) error {
	n, err := strconv.ParseUint(string(id), 10, 64)
	if err != nil {
		return err
	}
	return enc.EncodeUint64(n)
}

// emptyBody encodes to zero bytes, so packRequest sends an encrypted body holding nothing but padding, as the client
// does for some writes. A nil body would send no body at all.
type emptyBody struct{}

// EncodeMsgpack implements msgpack.CustomEncoder.
func (emptyBody) EncodeMsgpack(*msgpack.Encoder) error { return nil }
