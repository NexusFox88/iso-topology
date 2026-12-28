package drawing

import (
	"fmt"
	"strings"

	"github.com/NexusFox88/iso-topology/network"
)

// Each wiring lane connects two complete port addresses. Splitting a device
// into rows avoids bundles of overlapping paths at high port counts.
func (s *sheet) plan() {
	const w = 1440
	s.begin(w, 160+max(1, len(s.inv.Cables))*64, "Wiring plan", false)
	for i, h := range []string{"Rack / U", "Equipment", "Port", "Cable", "Port", "Equipment", "Rack / U"} {
		s.text([]int{44, 204, 456, 720, 984, 1236, 1396}[i], 106, 18, []string{"muted", "muted", "end muted", "middle muted", "muted", "end muted", "end muted"}[i], h)
	}
	for i, c := range s.inv.Cables {
		y := 152 + i*64
		s.group(c.ID, c.A+" — "+c.B+" · "+c.Medium)
		color := "#527997"
		if c.ID == s.focus.ID {
			color = "#c34d12"
			s.rect(24, y-32, w-48, 64, "#ffecd7")
		} else if i%2 == 0 {
			s.rect(24, y-32, w-48, 64, "#edf1f3")
		}
		s.rect(482, y-2, 476, 4, color)
		for j, end := range []string{c.A, c.B} {
			d := s.devices[network.Owner(end)]
			_, p, _ := strings.Cut(end, ":")
			pos := fmt.Sprintf("%s / %02d", short(d.Rack, 5), d.U)
			s.group(end, d.Name+" · "+end)
			s.text(44+j*1352, y+6, 18, []string{"mono muted", "mono muted end"}[j], pos)
			s.text(204+j*1032, y+6, 20, []string{"heavy", "heavy end"}[j], short(d.Name, 13))
			s.text(456+j*528, y+6, 18, []string{"mono end", "mono"}[j], short(p, 9))
			s.rect(474+j*476, y-8, 16, 16, color)
			s.end()
		}
		s.rect(604, y-22, 232, 44, color)
		s.text(720, y+6, 17, "mono middle white heavy", short(c.ID, 9)+" · "+short(c.Medium, 8))
		s.end()
	}
}

func (s *sheet) elevation() {
	const pitch = 20
	w := max(1280, len(s.inv.Racks)*640)
	s.begin(w, 206+s.units*pitch, "Rack elevation", false)
	for i, r := range s.inv.Racks {
		x := (w-len(s.inv.Racks)*640)/2 + i*640 + 74
		y := 144 + (s.units-r.Units)*pitch
		s.group(r.ID, r.Name)
		s.text(x, y-22, 24, "heavy", short(r.ID, 9)+"   "+short(r.Name, 22))
		s.text(x+500, y-22, 18, "mono end muted", fmt.Sprintf("%dU", r.Units))
		s.rect(x, y-4, 500, r.Units*pitch+8, "#293e52")
		for j := 0; j < r.Units; j++ {
			top := y + j*pitch
			s.rect(x+17, top, 466, pitch-1, "#ebeff2")
			s.text(x-12, top+15, 15, "end muted mono", fmt.Sprint(r.Units-j))
			for _, dx := range []int{6, 488} {
				s.rect(x+dx, top+7, 5, 6, "#a3b7c4")
			}
		}
		for _, d := range s.inv.Devices {
			if d.Rack != r.ID {
				continue
			}
			top := y + (r.Units-d.U-d.Height+1)*pitch
			h := d.Height * pitch
			s.group(d.ID, d.Name+" · "+d.Kind)
			fill, style := "#d4e3ef", "face"
			if d.Kind == "switch" || d.Kind == "router" {
				fill = "#235778"
				style = "white"
			}
			if d.Kind == "panel" {
				fill = "#375960"
				style = "white"
			}
			if s.selected(d) {
				fill = "#ffb262"
				style = "face"
			}
			s.rect(x+17, top, 466, h-1, fill)
			s.text(x+30, top+h/2+5, 16, style+" heavy", short(d.Name, 22))
			s.text(x+467, top+h/2+5, 15, "end mono "+style, position(d))
			s.end()
		}
		s.end()
	}
}

func position(d network.Device) string {
	if d.Height == 1 {
		return fmt.Sprintf("U%02d", d.U)
	}
	return fmt.Sprintf("U%02d–%02d", d.U, d.U+d.Height-1)
}
