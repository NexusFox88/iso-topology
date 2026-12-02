package geometry

// ScreenRect is an axis-aligned box in composite screen coords.
type ScreenRect struct{ X0, Y0, X1, Y1 float64 }

func (r ScreenRect) Intersects(o ScreenRect) bool {
	return r.X0 < o.X1 && o.X0 < r.X1 && r.Y0 < o.Y1 && o.Y0 < r.Y1
}

func (r ScreenRect) Inflate(m float64) ScreenRect {
	return ScreenRect{r.X0 - m, r.Y0 - m, r.X1 + m, r.Y1 + m}
}

func (r ScreenRect) Cx() float64 { return (r.X0 + r.X1) / 2 }

func (r ScreenRect) Cy() float64 { return (r.Y0 + r.Y1) / 2 }

// TextClearance is the no-touch margin between text and any other
// element, in screen units.
const TextClearance = 6.0

func Collides(c ScreenRect, obstacles []ScreenRect) bool {
	for _, o := range obstacles {
		if c.Intersects(o.Inflate(TextClearance)) {
			return true
		}
	}
	return false
}
