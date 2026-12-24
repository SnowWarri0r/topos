package station

import (
	"regexp"
)

var sgrWheelRe = regexp.MustCompile(`^(?:\x1b\[<(64|65);\d+;\d+[Mm])+$`)
var sgrWheelSingleRe = regexp.MustCompile(`\x1b\[<(64|65);\d+;\d+[Mm]`)

// parseSGRWheelSequence checks whether raw terminal input consists solely of
// SGR mouse wheel events (64=up, 65=down) and returns direction ("up"|"down") and tick count.
func parseSGRWheelSequence(raw []byte) (direction string, ticks int, ok bool) {
	if len(raw) == 0 || !sgrWheelRe.Match(raw) {
		return "", 0, false
	}
	matches := sgrWheelSingleRe.FindAllSubmatch(raw, -1)
	if len(matches) == 0 {
		return "", 0, false
	}
	upCount, downCount := 0, 0
	for _, m := range matches {
		if string(m[1]) == "64" {
			upCount++
		} else {
			downCount++
		}
	}
	if upCount >= downCount {
		return "up", upCount, true
	}
	return "down", downCount, true
}
