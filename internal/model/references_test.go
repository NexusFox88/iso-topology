package isotopo

import "testing"

func TestQuotedConnectorReferences(t *testing.T) {
	for _, tc := range []struct{ ref, id, anchor string }{
		{"api", "api", ""}, {"api.port-left", "api", "port-left"}, {"api.unknown.part", "api", "unknown.part"},
		{`"platform.api"`, `platform.api`, ""}, {`"platform.api".port-right`, `platform.api`, "port-right"},
	} {
		id, anchor, _ := SplitConnectorRef(tc.ref)
		if id != tc.id || anchor != tc.anchor {
			t.Fatalf("%s => (%s,%s)", tc.ref, id, anchor)
		}
	}
	for _, id := range []string{"api", "platform.api", `node "quoted"`} {
		ref := ConnectorRef(id, "port-left")
		got, anchor, explicit := SplitConnectorRef(ref)
		if got != id || anchor != "port-left" || !explicit {
			t.Fatal("reference roundtrip", id, ref)
		}
	}
}

func TestConnectorExplicitEmptyAnchor(t *testing.T) {
	for _, ref := range []string{"api.", `"platform.api".`} {
		_, anchor, explicit := SplitConnectorRef(ref)
		if anchor != "" || !explicit {
			t.Fatalf("lost explicit empty anchor: %s", ref)
		}
	}
}
