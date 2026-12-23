//go:build darwin

package metrics

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

var battPctRe = regexp.MustCompile(`(\d+)%`)

func collectPlatformExtras(ctx context.Context) (*proto.BatteryInfo, string) {
	var batt *proto.BatteryInfo
	var therm string

	tctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	if out, err := exec.CommandContext(tctx, "pmset", "-g", "batt").Output(); err == nil {
		s := string(out)
		if strings.Contains(s, "InternalBattery") {
			if m := battPctRe.FindStringSubmatch(s); len(m) == 2 {
				pct, _ := strconv.ParseFloat(m[1], 64)
				batt = &proto.BatteryInfo{
					Percent:  pct,
					Charging: strings.Contains(strings.ToLower(s), "charging") && !strings.Contains(strings.ToLower(s), "discharging"),
					Plugged:  strings.Contains(s, "AC Power"),
				}
			}
		}
	}

	if out, err := exec.CommandContext(tctx, "sysctl", "-n", "kern.memorystatus_vm_pressure_level").Output(); err == nil {
		switch strings.TrimSpace(string(out)) {
		case "1":
			therm = "normal"
		case "2":
			therm = "warn"
		case "4":
			therm = "critical"
		}
	}

	return batt, therm
}
