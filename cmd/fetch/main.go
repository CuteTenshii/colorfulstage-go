// Command fetch sends an authenticated request to any game-API path and prints the decoded MessagePack body as JSON,
// for endpoints the typed methods do not cover. It signs in with the configured account and hits the live game API.
// Example: go run ./cmd/fetch -path "path/to/endpoint"
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/CuteTenshii/colorfulstage-go"
)

func main() {
	path := flag.String("path", "", "API path after /api/ (required), e.g. path/to/endpoint")
	method := flag.String("method", "GET", "HTTP method")
	bodyJSON := flag.String("body", "", "request body as JSON (encoded to MessagePack); empty for none")
	credential := flag.String("credential", os.Getenv("PJSK_CREDENTIAL"), "credential JWT")
	deviceID := flag.String("device-id", os.Getenv("PJSK_DEVICE_ID"), "install id")
	timeout := flag.Duration("timeout", 30*time.Second, "request timeout")
	flag.Parse()

	if *path == "" || *credential == "" || *deviceID == "" {
		fmt.Fprintln(os.Stderr, "need -path and a credential + device id (flags or PJSK_* env); see -help")
		os.Exit(2)
	}

	var reqBody any
	if *bodyJSON != "" {
		if err := json.Unmarshal([]byte(*bodyJSON), &reqBody); err != nil {
			fmt.Fprintf(os.Stderr, "parse -body: %v\n", err)
			os.Exit(2)
		}
	}

	c := colorfulstage.New(colorfulstage.Config{Credential: *credential, DeviceID: *deviceID}, nil)

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	var out any
	err := c.Call(ctx, strings.ToUpper(*method), strings.TrimPrefix(*path, "/"), reqBody, &out)
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "fetch failed: %v\n", err)
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(os.Stderr, "encode: %v\n", err)
		os.Exit(1)
	}
}
