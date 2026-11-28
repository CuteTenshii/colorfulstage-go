package colorfulstage

import "github.com/vmihailenco/msgpack/v5"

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
