package main

import (
	"fmt"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// The demo owns exactly one dispatch edge. Splice only that edge and
// the new part so unrelated edits, comments and existing locks survive.
// Reject custom routing here instead of silently losing it.
func insertQueue(doc *iso.Document, src string) ([]byte, error) {
	const dispatch = `    - from: api.port-front
      to: worker.port-left
      routing: orthogonal
      arrow: triangle
      stroke:
        color: '#7DD6CE'
        width: 3.2
      waypoints:
      - wx: -19
        wy: 287.5
`
	const queued = `    - from: api.port-front
      to: queue.port-back
      routing: orthogonal
      arrow: triangle
      stroke:
        color: '#7DD6CE'
        width: 3.2
      waypoints:
      - wx: -19
        wy: 145
      - wx: -132.5
        wy: 145
    - from: queue.port-right
      to: worker.port-left
      routing: orthogonal
      arrow: triangle
      stroke:
        color: '#7DD6CE'
        width: 3.2
`
	const part = `    - id: queue
      label: Queue
      shape: rectangle
      icon: iso://glyph/queue/DCEBF2
      geom:
        w: 120
        d: 100
        h: 25
      style:
        palette:
          top: '#263D50'
          left: '#142636'
          right: '#1B3042'
        stroke:
          color: '#4D6B80'
          width: 1.3
        text:
          family: Source Sans Pro
          size: 32
          weight: '600'
          color: '#DCEBF2'
          orient: screen
          boxBg: '#263D50'
          boxBorder: '#4D6B80'
        effects:
          cornerRadius: 9
          dropShadow:
            dx: 0
            dy: 5
            blur: 8
            color: '#00000026'
          faceSplit: true
      offset:
        wx: -180.0
        wy: 250.0
        wz: 8
`
	if yamledit.FindPartIDLine(src, "queue") >= 0 {
		return nil, fmt.Errorf("the queue already exists")
	}
	at := yamledit.FindPartIDLine(src, "worker")
	lines := strings.Split(src, "\n")
	if at < 0 || strings.TrimSpace(lines[at]) != "- id: worker" {
		return nil, fmt.Errorf("use the original Worker in this exercise")
	}
	index := -1
	for i, e := range doc.Scene().Connectors {
		if e.From == "api.port-front" && e.To == "worker.port-left" {
			if index >= 0 {
				return nil, fmt.Errorf("multiple dispatch edges")
			}
			index = i
		}
	}
	if index < 0 {
		return nil, fmt.Errorf("expected API to connect directly to Worker")
	}
	start, end, ok := yamledit.ConnectorItemRange(src, index)
	if !ok || start <= at || strings.TrimSpace(strings.Join(lines[start:end], "\n")) != strings.TrimSpace(dispatch) {
		return nil, fmt.Errorf("the dispatch route has changed. Undo that edit before inserting the queue")
	}
	lines[at] = part + lines[at]
	lines[start] = strings.TrimSuffix(queued, "\n")
	return []byte(strings.Join(append(lines[:start+1], lines[end:]...), "\n")), nil
}
