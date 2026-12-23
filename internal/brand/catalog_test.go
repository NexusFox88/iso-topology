package brand

import "testing"

func TestPinnedCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range Archives() {
		for _, i := range a.Icons {
			if seen[i.SHA256] || len(i.SHA256) != 64 || i.Bytes <= 0 || i.File == "" || i.ID == "" || a.Namespace == "aws" && i.Size == 0 {
				t.Fatal(i)
			}
			seen[i.SHA256] = true
		}
	}
}
