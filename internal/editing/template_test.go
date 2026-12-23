package editing_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/provider"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

const startCanvas = "# owner\ncanvas:\n  padding: 64 # keep\n  iconMode: face\nnodes:\n  scene:\n    shape: composite\n    parts: []\n"

func TestCloudTemplateInsertion(t *testing.T) {
	for _, key := range provider.Templates() {
		t.Run(key, func(t *testing.T) {
			source, _ := provider.Template(key)
			want, err := input.ParseYAML([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			src := []byte(startCanvas)
			for n := 1; n <= 2; n++ {
				original := bytes.Clone(src)
				out, ids, err := editing.InsertCloudTemplate(src, key, nil)
				if err != nil {
					t.Fatalf("copy %d: %v", n, err)
				}
				if !bytes.Equal(src, original) || !bytes.Contains(out, []byte("padding: 64 # keep")) {
					t.Fatal("changed input")
				}
				doc, err := input.ParseAuthoredYAML(out)
				if err != nil {
					t.Fatal(err)
				}
				parts := doc.Scene().Parts
				if len(parts) != n*len(want.Scene().Parts) || len(doc.Scene().Connectors) != n*len(want.Scene().Connectors) || len(doc.Canvas.Scopes) != n*len(want.Canvas.Scopes) || len(doc.Canvas.ServiceAssets) != len(want.Canvas.ServiceAssets) {
					t.Fatal("incomplete or duplicated data")
				}
				for i, edge := range want.Scene().Connectors {
					copy := doc.Scene().Connectors[(n-1)*len(want.Scene().Connectors)+i]
					for ref, actual := range map[string]string{edge.From: copy.From, edge.To: copy.To} {
						id, port, _ := strings.Cut(ref, ".")
						if ids[id] == "" || (n == 1) != (ids[id] == id) || scenepkg.FindPart(doc, ids[id]) == nil || actual != ids[id]+"."+port {
							t.Errorf("lost endpoint %s → %s", ref, actual)
						}
					}
				}
				for i, s := range want.Canvas.Scopes {
					got := doc.Canvas.Scopes[(n-1)*len(want.Canvas.Scopes)+i]
					if got.ID != ids[s.ID] || len(got.Members) != len(s.Members) {
						t.Fatal("scope identity")
					}
					for j, id := range s.Members {
						if got.Members[j] != ids[id] {
							t.Fatal("scope references another copy")
						}
					}
				}
				src = out
			}
		})
	}
}
func TestCloudTemplateRejectsWithoutWriting(t *testing.T) {
	for _, key := range []string{"../aws-dual-az", "unknown", "aws-dual-az"} {
		src := []byte(startCanvas)
		if key == "aws-dual-az" {
			src = []byte(strings.Replace(startCanvas, "iconMode: face", "serviceAssets: {'cloud://aws@1/alb': 'conflict'}", 1))
		}
		old := bytes.Clone(src)
		out, ids, err := editing.InsertCloudTemplate(src, key, nil)
		if err == nil || ids != nil || !bytes.Equal(out, old) || !bytes.Equal(src, old) {
			t.Fatal(key, err)
		}
	}
}
