package iso25d

import (
	"crypto/sha256"
	"encoding/json"
	"github.com/NexusFox88/iso-topology/meshasset"
	"sync"
)

type nativeRasterEntry struct {
	key [32]byte
	svg string
}
type nativeRasterCache struct {
	mu      sync.Mutex
	entries []nativeRasterEntry
	bytes   int
}

var nativeRasters nativeRasterCache

func nativeRasterKey(o ConvertOpts, plan bool) ([32]byte, error) {
	// Only these options participate in model rasterization. Including the full
	// mesh protects programmatic clients who replace geometry/material fields.
	data, err := json.Marshal(struct {
		Mesh                     *meshasset.Mesh
		W, D, H, Margin          float64
		Plan, Shadow, Highlights bool
	}{o.Model, o.Width, o.Depth, o.Height, o.Margin, plan, o.Model.AssemblyShadowEnabled(), o.Model.AssemblyHighlightsEnabled()})
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}
func (c *nativeRasterCache) get(key [32]byte) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, e := range c.entries {
		if e.key == key {
			copy(c.entries[1:i+1], c.entries[:i])
			c.entries[0] = e
			return e.svg, true
		}
	}
	return "", false
}
func (c *nativeRasterCache) put(key [32]byte, svg string) {
	const maxBytes = 8 << 20
	if len(svg) > maxBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.entries {
		if e.key == key {
			return
		}
	}
	for len(c.entries) > 0 && (c.bytes+len(svg) > maxBytes || len(c.entries) >= 64) {
		last := len(c.entries) - 1
		c.bytes -= len(c.entries[last].svg)
		c.entries = c.entries[:last]
	}
	c.entries = append(c.entries, nativeRasterEntry{})
	copy(c.entries[1:], c.entries)
	c.entries[0] = nativeRasterEntry{key, svg}
	c.bytes += len(svg)
}
