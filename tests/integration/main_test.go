package integration_test

import (
	"fmt"
	"os"
	"testing"
)

// Existing fixtures stay at the checkout root; only this test process changes cwd.
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
