package nodecraft

import (
	"embed"
	"fmt"
	"github.com/NexusFox88/iso-topology/meshasset"
)

// Recipes are authored product assets, not copied generator implementation.
//
//go:embed presets/*.pipe
var recipes embed.FS

type Preset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	NameZH      string `json:"name_zh"`
	Description string `json:"description"`
}

func Presets() []Preset {
	return []Preset{
		{"service", "Service", "服务", "Compact service module with a layered shell and status indicator."},
		{"gateway", "Gateway", "网关", "Low enclosure with three network sockets."},
		{"database", "Database", "数据库", "Stacked cylindrical storage with distinct bands."},
		{"queue", "Queue", "队列", "Ordered message modules on a shared tray."},
		{"storage", "Storage", "存储", "Compact storage enclosure with a recessed cover."},
		{"cluster", "Cluster", "集群", "Paired compute modules on one platform."},
		{"cloud", "Cloud", "云服务", "Rounded ceramic cloud silhouette."},
		{"accelerator", "Accelerator", "加速计算", "Four compute packages with heat sinks on a compact circuit board."},
		{"vector-index", "Vector index", "向量索引", "Three independently indexed partitions on a shared storage base."},
	}
}
func PresetRecipe(id string) (string, error) {
	for _, p := range Presets() {
		if p.ID == id {
			b, e := recipes.ReadFile("presets/" + id + ".pipe")
			return string(b), e
		}
	}
	return "", fmt.Errorf("unknown node appearance preset %q", id)
}

// Builtin is implemented by the generated catalog. Assets remain self-contained
// and require neither a generator nor a network connection to render.
func Builtin(id string) (meshasset.Asset, error) {
	a, ok := builtinAssets[id]
	if !ok {
		return meshasset.Asset{}, fmt.Errorf("unknown node appearance preset %q", id)
	}
	recipe, err := PresetRecipe(id)
	if err != nil {
		return meshasset.Asset{}, err
	}
	a.Recipe = &meshasset.RecipeSource{Format: meshasset.RecipeFormat, Code: recipe, RuntimeSHA256: RuntimeSHA256}
	return a, nil
}
