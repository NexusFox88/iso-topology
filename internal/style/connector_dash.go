package style

import (
	"math"
	"strconv"
	"strings"
)

// ConnectorDash expands author-facing names once for both projections.
// Preserve SVG length units and the original numeric spelling for existing diagrams.
func ConnectorDash(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	switch s {
	case "", "none", "solid":
		return "", true
	case "dashed":
		return "6 5", true
	case "dotted":
		return "2 4", true
	}
	positive := false
	for _, chunk := range strings.Split(s, ",") {
		fields := strings.Fields(chunk)
		if len(fields) == 0 {
			return "", false
		}
		for _, v := range fields {
			for _, unit := range []string{"px", "pt", "pc", "mm", "cm", "in", "em", "ex", "%", "Q", "rem", "vh", "vw"} {
				if strings.HasSuffix(v, unit) {
					v = strings.TrimSuffix(v, unit)
					break
				}
			}
			if strings.ContainsAny(v, "xX_") {
				return "", false
			}
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
				return "", false
			}
			positive = positive || n > 0
		}
	}
	if !positive {
		return "", true
	}
	return raw, true
}
