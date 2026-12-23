// Package brand identifies unmodified vendor artwork by content. The catalog
// contains checksums and archive paths only. It never loads a file or URL.
package brand

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
)

type Archive struct {
	Namespace string `json:"namespace"`
	Version   string `json:"version"`
	Filename  string `json:"filename"`
	Archive   string `json:"archive"`
	Source    string `json:"source"`
	Icons     []Icon `json:"icons"`
}
type Icon struct {
	Bytes    int     `json:"bytes"`
	ID       string  `json:"id"`
	File     string  `json:"file"`
	SHA256   string  `json:"sha256"`
	Size     float64 `json:"size,omitempty"`
	Name     string  `json:"name,omitempty"`
	Category string  `json:"category,omitempty"`
}

//go:embed catalog.json
var catalog []byte
var archives []Archive
var lengths = map[int]bool{}
var byHash = map[string]Icon{}

func init() {
	if err := json.Unmarshal(catalog, &archives); err != nil {
		panic(err)
	}
	for _, p := range archives {
		for _, i := range p.Icons {
			byHash[i.SHA256] = i
			lengths[base64.StdEncoding.EncodedLen(i.Bytes)] = true
		}
	}
}

// Archives returns the reviewed releases. Treat their contents as read-only.
func Archives() []Archive { return archives }

func Find(key string) *Archive {
	for n, p := range archives {
		if key == p.Namespace+"@"+p.Version {
			return &archives[n]
		}
	}
	return nil
}

// Identify also works when a project is reopened with no local packs.
func Identify(uri string) (Icon, bool) {
	if !strings.HasPrefix(uri, "data:image/") {
		return Icon{}, false
	}
	head, data, _ := strings.Cut(uri, ",")
	if head != "data:image/png;base64" && head != "data:image/svg+xml;base64" || !lengths[len(data)] {
		return Icon{}, false
	}
	b, e := base64.StdEncoding.DecodeString(data)
	if e != nil {
		return Icon{}, false
	}
	h := sha256.Sum256(b)
	i, ok := byHash[hex.EncodeToString(h[:])]
	return i, ok
}
