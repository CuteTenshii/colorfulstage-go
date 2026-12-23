// Command check-update asks the live game server for its current app version and compares it with the one this library
// pins. It needs no account and never signs in.
// It exits with 0 when the pinned version is current, 3 when it needs an update, and 1 when the check fails.
// Example: go run ./cmd/check-update
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/CuteTenshii/colorfulstage-go"
)

const (
	exitFailed      = 1
	exitNeedsUpdate = 3
)

func main() {
	timeout := flag.Duration("timeout", 30*time.Second, "request timeout")
	flag.Parse()

	current, err := currentVersion(*timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check failed: %v\n", err)
		os.Exit(exitFailed)
	}

	fmt.Printf("pinned:  %s\ncurrent: %s\n", colorfulstage.TargetAppVersion, current)
	if current != colorfulstage.TargetAppVersion {
		fmt.Println("update needed")
		os.Exit(exitNeedsUpdate)
	}
	fmt.Println("up to date")
}

func currentVersion(timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	sys, err := colorfulstage.New(colorfulstage.Config{}, nil).GetSystem(ctx)
	if err != nil {
		return "", err
	}
	current, err := sys.CurrentVersion()
	if err != nil {
		return "", err
	}
	return current.AppVersion, nil
}
