package isotopo

import (
	"fmt"
	"os"
	"testing"
)

// Fixtures remain at the repository root. Only this test process changes
// directory; production code never depends on the source checkout.
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
