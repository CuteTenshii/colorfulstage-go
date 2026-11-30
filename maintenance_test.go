package colorfulstage

import (
	"context"
	"testing"
)

// Real servers' encrypted answers to GET module-maintenance/{module}.
const (
	capturedMySekaiMaintenance = "daca6eafc573b2c134a106421674c94c97af26c1ec72f91e28815ce45408c78c" +
		"76e4169e6d30ef339f21eb38b8c8ebaf"
	capturedMySekaiRoomMaintenance = "daca6eafc573b2c134a106421674c94c3fa1f81049abaec70254d22ca81530d9" +
		"b11fd075bda8335efd96ce4bd209b560"
	capturedBillingShopMaintenance = "daca6eafc573b2c134a106421674c94c4697e92350fe4586f83eaa30d2dff611" +
		"9f1378d67533447fd4564cea8598fa9b"
)

const moduleMaintenancePattern = "GET /module-maintenance/{module}"

func TestGetModuleMaintenanceDecodesCapturedResponses(t *testing.T) {
	tests := []struct {
		module   ModuleMaintenanceType
		capture  string
		wantType string
	}{
		{ModuleMySekai, capturedMySekaiMaintenance, "mysekai"},
		{ModuleMySekaiRoom, capturedMySekaiRoomMaintenance, "mysekai_room"},
		{ModuleBillingShop, capturedBillingShopMaintenance, "billing_shop"},
	}
	for _, tt := range tests {
		t.Run(string(tt.module), func(t *testing.T) {
			c, got := serveSignedIn(t, mustDecodeHex(t, tt.capture), moduleMaintenancePattern)

			resp, err := c.GetModuleMaintenance(context.Background(), tt.module)
			if err != nil {
				t.Fatalf("GetModuleMaintenance: %v", err)
			}
			if want := "/module-maintenance/" + string(tt.module); got.uri != want {
				t.Errorf("path = %q, want %q", got.uri, want)
			}
			if want := (ModuleMaintenanceResponse{ModuleMaintenanceType: tt.wantType}); resp != want {
				t.Errorf("module maintenance = %+v, want %+v", resp, want)
			}
		})
	}
}

func TestGetModuleMaintenanceReportsOngoing(t *testing.T) {
	c, _ := serveSignedIn(t, map[string]any{"moduleMaintenanceType": "mysekai", "isOngoing": true},
		moduleMaintenancePattern)

	resp, err := c.GetModuleMaintenance(context.Background(), ModuleMySekai)
	if err != nil {
		t.Fatalf("GetModuleMaintenance: %v", err)
	}
	if !resp.IsOngoing {
		t.Errorf("IsOngoing = false, want true")
	}
}
