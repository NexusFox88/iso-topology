package geometry

import (
	"math"
	"strconv"
)

func Min2(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func Max2(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func ConnectorFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func SvgCoord(v float64) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 2, 64), 64)
	return f
}

func WorldLerp(a, b [3]float64, t float64) (w [3]float64) {
	for i := range w {
		w[i] = a[i] + t*(b[i]-a[i])
	}
	return
}
