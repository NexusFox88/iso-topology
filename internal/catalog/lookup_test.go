package catalog

import (
	"encoding/json"
	"github.com/NexusFox88/iso-topology/iso25d"
	"strings"
	"testing"
)

func TestInstalledLookup(t *testing.T) {
	result, err := Lookup("icons", "iso://glyph/kafka/FFFFFF, Redis, iso://glyph/user,missingXYZ_42")
	var got []Match
	if err != nil || json.Unmarshal([]byte(result), &got) != nil || len(got) != 4 {
		t.Fatal(result, err)
	}
	for _, row := range got[:3] {
		if len(row.Values) == 0 {
			t.Fatal(row)
		}
		for _, v := range row.Values {
			if !iso25d.KnownIsoIconURI(v) {
				t.Fatal(v)
			}
		}
	}
	if got[0].Values[0] != "iso://si/apachekafka/FFFFFF" || got[2].Values[0] != "iso://glyph/user" || got[3].Status != "unknown" || len(got[3].Values) != 0 {
		t.Fatal(result)
	}
	for _, q := range []string{"", "a,,b", strings.Repeat("a,", 48) + "b", strings.Repeat("a", 4097)} {
		if _, err := Lookup("icons", q); err == nil {
			t.Fatal("accepted unbounded or empty lookup")
		}
	}
}

func TestRoleLookupIsNeverABrandSubstitution(t *testing.T) {
	for _, term := range []string{"load balancer", "cdn", "object-storage", "server", "metrics", "file", "service"} {
		m := MatchIcon(term)
		if m.Status != "alternative" || len(m.Values) != 1 || !strings.HasPrefix(m.Values[0], "iso://glyph/") || !iso25d.KnownIsoIconURI(m.Values[0]) {
			t.Fatal(m)
		}
	}
	for _, name := range []string{"Landmark Server Alpha", "iso://si/loadbalancer", "storage-pro-unknown"} {
		if m := MatchIcon(name); m.Status != "unknown" || len(m.Values) != 0 {
			t.Fatal(m)
		}
	}
}
