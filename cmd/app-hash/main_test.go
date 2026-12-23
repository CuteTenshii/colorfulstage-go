package main

import (
	"encoding/binary"
	"errors"
	"testing"
)

const (
	debugHash      = "11111111-1111-4111-8111-111111111111"
	productionHash = "22222222-2222-4222-8222-222222222222"
)

func unityStrings(fields ...string) []byte {
	var out []byte
	for _, f := range fields {
		out = binary.LittleEndian.AppendUint32(out, uint32(len(f))) //nolint:gosec // G115: short test strings
		out = append(out, f...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	return out
}

func TestFindBuildPicksProductionIOS(t *testing.T) {
	data := unityStrings(
		"debug_ios", "", "com.example.debug", "1.8.0", "", debugHash,
		"production_android", "", "com.example.game", "7.0.1", "", debugHash,
		"production_ios", "", "7", "0", "2", "", "com.example.game", "7.0.2", "", productionHash,
		"promotion_ios", "", "com.example.promo", "6.0.0", "", debugHash,
	)

	got, err := findBuild(data)
	if err != nil {
		t.Fatal(err)
	}
	if want := (build{version: "7.0.2", hash: productionHash}); got != want {
		t.Errorf("findBuild = %+v, want %+v", got, want)
	}
}

func TestFindBuildSkipsNameOutsideProfile(t *testing.T) {
	data := unityStrings("production_ios")
	data = append(data, 0xff, 0xff, 0xff, 0xff)
	data = append(data, unityStrings("production_ios", "", "7.0.2", "", productionHash)...)

	got, err := findBuild(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.hash != productionHash {
		t.Errorf("hash = %q, want %q", got.hash, productionHash)
	}
}

func TestFindBuildNotFound(t *testing.T) {
	profile := unityStrings("production_ios", "", "7.0.2", "", productionHash)
	tests := map[string][]byte{
		"empty":            nil,
		"other profile":    unityStrings("debug_ios", "", "1.8.0", "", debugHash),
		"truncated hash":   profile[:len(profile)-1],
		"truncated length": append(unityStrings("production_ios"), 1, 0),
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if got, err := findBuild(data); !errors.Is(err, errNotFound) {
				t.Errorf("findBuild = %+v, %v; want errNotFound", got, err)
			}
		})
	}
}
