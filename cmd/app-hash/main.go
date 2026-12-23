// Command app-hash prints the app version and hash (X-App-Version and X-App-Hash) stored in the game's
// resources.assets, which is at Payload/ColorfulStage.app/Data/resources.assets in the IPA. It works
// offline.
// Example: go run ./cmd/app-hash path/to/resources.assets
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"

	"github.com/google/uuid"
)

const (
	// The file also holds debug, develop and load profiles, each with a hash of its own.
	profileName = "production_ios"

	lengthSize      = 4
	uuidLength      = 36
	maxStringLength = 256
	maxFields       = 32
)

var errNotFound = errors.New("no " + profileName + " profile with an app hash")

type build struct {
	version string
	hash    string
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: app-hash path/to/resources.assets")
		os.Exit(2)
	}

	data, err := os.ReadFile(os.Args[1]) //nolint:gosec // G703: the user picks the file to read
	if err != nil {
		fmt.Fprintf(os.Stderr, "read assets: %v\n", err)
		os.Exit(1)
	}
	b, err := findBuild(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", os.Args[1], err)
		os.Exit(1)
	}
	fmt.Printf("version: %s\nhash:    %s\n", b.version, b.hash)
}

// findBuild returns the version and hash of the production iOS profile in a Unity serialized file.
func findBuild(data []byte) (build, error) {
	name := binary.LittleEndian.AppendUint32(nil, uint32(len(profileName)))
	name = append(name, profileName...)

	for from := 0; ; {
		i := bytes.Index(data[from:], name)
		if i < 0 {
			return build{}, errNotFound
		}
		start := from + i
		if b, ok := parseProfile(data, start); ok {
			return b, nil
		}
		from = start + len(name)
	}
}

// parseProfile reads the profile's string fields from offset until the hash, which follows the version. Between the two
// is an empty field, so the version is the last non-empty string before the hash.
func parseProfile(data []byte, offset int) (build, bool) {
	var version string
	for range maxFields {
		s, next, ok := readString(data, offset)
		if !ok {
			return build{}, false
		}
		if len(s) == uuidLength && uuid.Validate(s) == nil {
			return build{version: version, hash: s}, true
		}
		if s != "" {
			version = s
		}
		offset = next
	}
	return build{}, false
}

// readString decodes a Unity string: a little-endian uint32 length, the bytes, then padding to a 4-byte file offset.
func readString(data []byte, offset int) (s string, next int, ok bool) {
	if offset+lengthSize > len(data) {
		return "", 0, false
	}
	length := binary.LittleEndian.Uint32(data[offset:])
	if length > maxStringLength {
		return "", 0, false
	}
	start := offset + lengthSize
	end := start + int(length)
	if end > len(data) {
		return "", 0, false
	}
	return string(data[start:end]), (end + 3) &^ 3, true
}
