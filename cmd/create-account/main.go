// Command create-account registers a new Project SEKAI: Colorful Stage! (EN) account and prints the credentials to
// configure it with. It registers against SEGA's production servers, breaking their terms of service, so run it
// deliberately, and against the build the library pins, so update the library if that build is stale.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/CuteTenshii/colorfulstage-go"
	"github.com/google/uuid"
)

func main() {
	deviceID := flag.String("device-id", os.Getenv("PJSK_DEVICE_ID"), "install id to register with; generated when empty")
	timeout := flag.Duration("timeout", 30*time.Second, "request timeout")
	flag.Parse()

	if *deviceID == "" {
		*deviceID = uuid.NewString()
	}

	cfg := colorfulstage.Config{DeviceID: *deviceID}

	fmt.Fprintln(os.Stderr, "Registering a new account against the live Project SEKAI API.")

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	// Registration is sessionless, so the client needs no session store.
	reg, err := colorfulstage.New(cfg, nil).Register(ctx)
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "registration failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintln(os.Stderr, "Account created. Configure the service account with:")
	fmt.Printf("PJSK_CREDENTIAL=%s\n", reg.Credential)
	fmt.Printf("PJSK_DEVICE_ID=%s\n", *deviceID)
}
