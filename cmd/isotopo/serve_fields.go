package main

import (
	"crypto/sha256"
	"encoding/json"
	"sync"

	iso "github.com/NexusFox88/iso-topology"
)

// studioFieldSnapshot retains only the last displayed design for field reads and edits.
// It is a derivative, not layout history: callers must supply exactly matching
// source and state, and a miss uses the ordinary validated design pipeline.
// One entry bounds retention; concurrent requests can evict but never cross-use
// another source/state pair. Edits reuse verified geometry; cache misses retain
// the full pipeline.
type studioFieldSnapshot struct {
	mu     sync.Mutex
	key    [32]byte
	result *iso.DesignResult
}

func studioFieldKey(format string, source []byte, options iso.DesignOptions) ([32]byte, bool) {
	if options.Previous == nil || options.Reflow {
		return [32]byte{}, false
	}
	// Effective reading options matter even when the caller omitted them.
	if options.Purpose == "" {
		options.Purpose = options.Previous.Purpose
	}
	if options.Width == 0 {
		options.Width = options.Previous.DisplayWidth
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		return [32]byte{}, false
	}
	h := sha256.New()
	h.Write([]byte(format))
	h.Write([]byte{0})
	h.Write(source)
	h.Write([]byte{0})
	h.Write(encoded)
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key, true
}

func (s *studioFieldSnapshot) remember(format string, source []byte, result iso.DesignResult) {
	key, ok := studioFieldKey(format, source, iso.DesignOptions{Previous: &result.State})
	if !ok {
		return
	}
	// Field reads and edits need the resolved document and private defect baseline,
	// but not the serialized SVG/report.
	// The private document stays in this value; other exported data is discarded.
	result.Scene = iso.SceneResult{}
	result.Report = iso.RenderReport{}
	result.Issues = nil
	s.mu.Lock()
	s.key, s.result = key, &result
	s.mu.Unlock()
}

func (s *studioFieldSnapshot) fields(format string, source []byte, options iso.DesignOptions, kind, id string, ci int) ([]iso.Field, error, bool) {
	key, ok := studioFieldKey(format, source, options)
	if !ok {
		return nil, nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.result == nil || key != s.key {
		return nil, nil, false
	}
	fields, err := s.result.Fields(format, source, kind, id, ci)
	return fields, err, true
}

// design returns a read-only value, never a mutable session history. The caller
// must not modify its maps or resolved document; editing clones placement state.
func (s *studioFieldSnapshot) design(format string, source []byte, options iso.DesignOptions) (iso.DesignResult, bool) {
	key, ok := studioFieldKey(format, source, options)
	if !ok {
		return iso.DesignResult{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.result == nil || key != s.key {
		return iso.DesignResult{}, false
	}
	return *s.result, true
}
