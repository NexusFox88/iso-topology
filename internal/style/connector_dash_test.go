package style

import "testing"

func TestConnectorDash(t *testing.T) {
	for raw, want := range map[string]string{"dashed": "6 5", "dotted": "2 4", "solid": "", "7 5": "7 5", "1.5, 2": "1.5, 2", "0 4": "0 4", "4px 20%": "4px 20%"} {
		if got, ok := ConnectorDash(raw); !ok || got != want {
			t.Errorf("%q => %q (%t)", raw, got, ok)
		}
	}
	for _, bad := range []string{"-1 2", "NaN", "3,,4", "1.2.3", "abc", "Inf"} {
		if _, ok := ConnectorDash(bad); ok {
			t.Error(bad)
		}
	}
}
