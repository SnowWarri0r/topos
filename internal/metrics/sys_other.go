//go:build !darwin

package metrics

import (
	"context"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func collectPlatformExtras(ctx context.Context) (*proto.BatteryInfo, string) {
	return nil, ""
}
