package drawing

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/NexusFox88/iso-topology/network"
)

const (
	slope = 0.57735026919 // tan(30°)
	bay   = 720
	inset = 54
	face  = 282
	depth = 176
	unit  = 14
	roof  = 224
)

type point struct{ x, y float64 }

func (p point) right(dx float64) point { return point{p.x + dx, p.y + dx*slope} }
func (p point) back(dx float64) point  { return point{p.x + dx, p.y - dx*slope} }
func (p point) down(dy float64) point  { return point{p.x, p.y + dy} }
func (p point) String() string         { return fmt.Sprintf("%.2f,%.2f", p.x, p.y) }
func (s *sheet) panel(p point, w, d float64, fill, stroke string) {
	s.write(`<polygon points="%s %s %s %s" fill="%s" stroke="%s"/>`, p, p.right(w), p.right(w).back(d), p.back(d), fill, stroke)
}
func (s *sheet) front(p point) {
	s.write(`<g transform="matrix(1 %.6f 0 1 %.2f %.2f)">`, slope, p.x, p.y)
}

func (s *sheet) iso() {
	w := max(1440, len(s.inv.Racks)*bay)
	h := roof + s.units*unit + 254
	title := "Rack layout"
	if s.focus.ID != "" {
		title = "Cable trace"
	}
	s.begin(w, h, title, true)
	s.WriteString(`<defs>
 <linearGradient id="chassis" x2=".25" y2="1"><stop stop-color="#6588a5"/><stop offset="1" stop-color="#243d56"/></linearGradient>
 <linearGradient id="hot" x2=".25" y2="1"><stop stop-color="#ec994e"/><stop offset="1" stop-color="#86431b"/></linearGradient>
 <linearGradient id="glass" x2="1" y2="1"><stop stop-color="#224064" stop-opacity=".7"/><stop offset="1" stop-color="#356283" stop-opacity=".12"/></linearGradient>
 <linearGradient id="lid" x2=".7" y2="1"><stop stop-color="#487699"/><stop offset="1" stop-color="#213551"/></linearGradient>
 <linearGradient id="steel" x2=".1" y2="1"><stop stop-color="#dae6f0"/><stop offset="1" stop-color="#7d9db6"/></linearGradient>
 </defs>`)
	for i := -w; i < 2*w; i += 72 {
		p := point{float64(i), float64(h)}
		s.write(`<path d="M%s l520 -300.22 M%s l-520 -300.22" fill="none" stroke="#1b2a3c"/>`, p, p)
	}
	ends := map[string]point{}
	for i, r := range s.inv.Racks {
		origin := point{float64((w-len(s.inv.Racks)*bay)/2 + i*bay + inset), float64(roof + (s.units-r.Units)*unit)}
		s.rack(r, origin, ends)
	}
	if s.focus.ID != "" {
		a, b := ends[s.focus.A], ends[s.focus.B]
		route := func(p point, id string) []point {
			d := s.devices[network.Owner(id)]
			var x float64
			for i, r := range s.inv.Racks {
				if r.ID == d.Rack {
					x = float64((w-len(s.inv.Racks)*bay)/2 + i*bay + inset + face + 22)
				}
			}
			stub := p.back(-14)
			return []point{p, stub, stub.right(x - stub.x)}
		}
		left, right := route(a, s.focus.A), route(b, s.focus.B)
		l, r := left[2], right[2]
		if l.x != r.x {
			// A ladder tray above the cabinet keeps long runs clear of the face.
			dir := math.Copysign(1, r.x-l.x)
			top := point{l.x, 300}
			left = append(left, top)
			for x := l.x; x != r.x; x += bay * dir {
				p := point{x, 300}
				q := point{x + bay*dir, 300}
				mid := point{x + bay*dir/2, 300 - bay*slope/2}
				s.write(`<path d="M%s L%s %s" fill="none" stroke="#34475b" stroke-width="16" stroke-linejoin="round"/>`, p, mid, q)
				left = append(left, mid, q)
			}
		}
		slices.Reverse(right)
		s.wire(append(left, right...))
	}
}

func (s *sheet) rack(r network.Rack, o point, ends map[string]point) {
	height := r.Units * unit
	base := o.down(float64(height))
	s.group(r.ID, r.Name)
	s.panel(base.down(15).right(-20), face+40, depth+20, "#080e18", "#2c465f")
	s.panel(base, face, depth, "#21374d", "#6894b5")
	for _, p := range []point{o.back(depth), o.back(depth).right(face)} {
		s.write(`<path d="M%s v%d" stroke="#42617d" stroke-width="6"/>`, p, height)
	}
	// Backplane and side rails show through unoccupied units.
	s.front(o.back(depth))
	s.rect(0, 0, face, height, "#16273b")
	for i := 0; i < height; i += unit * 2 {
		s.rect(0, i, face, 1, "#2a435a")
	}
	s.end()
	right := o.right(face)
	s.write(`<polygon points="%s %s %s %s" fill="url(#glass)" stroke="#597a96"/>`, right, right.back(depth), base.right(face).back(depth), base.right(face))
	var devices []network.Device
	for _, d := range s.inv.Devices {
		if d.Rack == r.ID {
			devices = append(devices, d)
		}
	}
	slices.SortFunc(devices, func(a, b network.Device) int { return a.U - b.U })
	for _, d := range devices {
		p := o.down(float64((r.Units - d.U - d.Height + 1) * unit))
		s.hardware(d, p, ends)
	}
	s.front(o)
	for _, x := range []int{0, face - 7} {
		s.rect(x, 0, 7, height, "#7291ab")
		for i := 0; i < height; i += unit {
			s.rect(x+2, i+4, 3, 5, "#1c2e43")
		}
	}
	s.end()
	s.panel(o, face, depth, "url(#lid)", "#7f9fbb")
	for i := 0; i < 22; i++ {
		s.panel(o.right(float64(42+i*9)).back(42), 4, 92, "#1c3048", "none")
	}
	s.front(o.down(-8))
	s.rect(0, 0, face, 10, "#7996ae")
	s.end()
	s.write(`<path d="M%s l%d %.2f" stroke="#6588a7" stroke-width="6"/>`, right, depth, -slope*depth)
	s.callouts(o, r, devices)
	s.text(int(o.x)-6, int(base.y)+114, 24, "heavy", short(r.Name, 10))
	s.text(int(o.x)-6, int(base.y)+146, 17, "mono muted", fmt.Sprintf("RACK %s  /  %dU", short(r.ID, 5), r.Units))
	s.end()
}

func (s *sheet) hardware(d network.Device, p point, ends map[string]point) {
	h := d.Height * unit
	selected := s.selected(d)
	fill := "url(#steel)"
	lid := "url(#chassis)"
	if d.Kind == "panel" {
		fill = "#81afbb"
		lid = "#2d5361"
	}
	if d.Kind == "router" || d.Kind == "switch" {
		fill = "#78c8ee"
		lid = "#23618f"
	}
	if selected {
		fill = "#ffb663"
		lid = "url(#hot)"
	}
	s.group(d.ID, position(d)+" · "+d.Name)
	r := p.right(face)
	s.write(`<polygon points="%s %s %s %s" fill="#213d58" stroke="#6183a2"/>`, r, r.back(depth-8), r.back(depth-8).down(float64(h)), r.down(float64(h)))
	s.panel(p, face, depth-8, lid, "#698ba5")
	if h >= unit*2 {
		for _, dx := range []int{20, face - 24} {
			s.panel(p.right(float64(dx)), 3, depth-8, "#a8c2d7", "none")
		}
		for i := 0; i < 15; i++ {
			s.panel(p.back(90).right(float64(70+i*10)), 5, 48, "#223c53", "none")
		}
		for i := 0; i < 18; i++ {
			s.write(`<path d="M%s v%d" stroke="#102335" stroke-width="3"/>`, r.back(float64(24+i*6)).down(6), h-12)
		}
	}
	s.front(p)
	s.rect(0, 0, face, h-1, fill)
	s.rect(13, h/2-2, 5, 5, "#116355")
	if d.Kind == "storage" && h >= 42 {
		for i := 0; i < 6; i++ {
			x := 103 + i*9
			s.rect(x, 6, 8, h-12, "#223e58")
			s.rect(x+2, 10, 4, h-25, "#627e97")
			s.rect(x+2, h-12, 4, 3, "#59ebc4")
		}
	} else if h >= 28 {
		for x := 115; x < 158; x += 4 {
			s.rect(x, 5, 2, h-10, "#345066")
		}
	}
	s.text(25, h/2+4, 12, "face heavy", short(d.Name, 10))
	for i, port := range d.Ports {
		key := d.ID + ":" + port
		x := 174 + float64(i)*84/float64(max(1, len(d.Ports)-1))
		ends[key] = p.right(x).down(float64(h) / 2)
		if len(d.Ports) <= 10 || key == s.focus.A || key == s.focus.B {
			s.group(key, key)
			s.rect(int(x)-5, h/2-4, 10, 8, "#17283b")
			s.rect(int(x)-3, h/2+1, 6, 2, "#9ebbc6")
			s.end()
		}
	}
	s.end()
	s.end()
}

// Callouts sit outside the cabinet, after all hardware has been painted.
// Move the lower callout down for adjacent 1U equipment.
func (s *sheet) callouts(o point, r network.Rack, devices []network.Device) {
	last := 0
	for i := len(devices) - 1; i >= 0; i-- {
		d := devices[i]
		if !s.selected(d) {
			continue
		}
		key := s.focus.A
		if network.Owner(key) != d.ID {
			key = s.focus.B
		}
		_, port, _ := strings.Cut(key, ":")
		point := o.right(face).back(depth).down((float64(r.Units-d.U+1) - float64(d.Height)/2) * unit)
		x, y := int(point.x)+32, int(point.y)
		labelY := max(y, last+82)
		last = labelY
		s.write(`<path d="M%d %d h6 l14 %d h5" stroke="#ffb567" stroke-width="1.6" fill="none"/>`, int(point.x), y, labelY-y)
		s.text(x, labelY-4, 20, "heavy", short(d.Name, 11))
		s.text(x, labelY+21, 17, "mono accent", short(port, 13))
		s.text(x, labelY+43, 15, "mono muted", position(d))
	}
}
func (s *sheet) wire(points []point) {
	var path strings.Builder
	for i, p := range points {
		if i == 0 {
			path.WriteString("M")
		} else {
			path.WriteString(" L")
		}
		path.WriteString(p.String())
	}
	s.group(s.focus.ID, s.focus.A+" — "+s.focus.B)
	s.write(`<g stroke-linejoin="round" fill="none"><path d="%s" stroke="#291a0d" stroke-width="9"/><path d="%s" stroke="#ff9d38" stroke-width="5"/>`, path.String(), path.String())
	if s.options.Motion {
		s.write(`<path d="%s" class="trace" stroke="#fff4d7" stroke-width="3" stroke-dasharray="12 48"/>`, path.String())
	}
	for _, p := range []point{points[0], points[len(points)-1]} {
		s.write(`<circle cx="%.2f" cy="%.2f" r="7" stroke="#fff2dc" stroke-width="3" fill="#d64b00"/>`, p.x, p.y)
	}
	s.end()
	s.end()
}
