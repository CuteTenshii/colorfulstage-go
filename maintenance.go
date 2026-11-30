package colorfulstage

import (
	"context"
	"net/http"
)

// ModuleMaintenanceType names a game module that can go into maintenance on its own, as it appears in the
// module-maintenance path.
type ModuleMaintenanceType string

// The modules seen live. The server answers with the name lowercased (mysekai, mysekai_room, billing_shop).
const (
	ModuleMySekai     ModuleMaintenanceType = "MYSEKAI"
	ModuleMySekaiRoom ModuleMaintenanceType = "MYSEKAI_ROOM"
	ModuleBillingShop ModuleMaintenanceType = "BILLING_SHOP"
)

// GetModuleMaintenance reports whether one game module is under maintenance while the rest of the game stays up. A
// whole-server maintenance still fails with ErrMaintenance. Returns ErrNotConfigured when the service account is
// unset.
func (c *Client) GetModuleMaintenance(
	ctx context.Context, module ModuleMaintenanceType,
) (ModuleMaintenanceResponse, error) {
	var resp ModuleMaintenanceResponse
	if err := c.Call(ctx, http.MethodGet, "module-maintenance/"+string(module), nil, &resp); err != nil {
		return ModuleMaintenanceResponse{}, err
	}
	return resp, nil
}
