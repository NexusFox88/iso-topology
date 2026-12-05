// Package nodecraft builds portable node appearances from authored recipes.
// The separately distributed model-building program is never required to open
// or render an existing project. No host filesystem or network API is exposed
// to the program; all product persistence remains outside this boundary.
package nodecraft

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/NexusFox88/iso-topology/meshasset"
)

const RuntimeRevision = "afa9ca56b33616542f741b6ebda256ad27cc92d1"
const RuntimeSHA256 = "a899888f3be36e9f636aae9c8dd52ff0c703d9c8b361ee88929643bcb9f4d2af"
const RuntimeURL = "https://raw.githubusercontent.com/wrong-nebula/forma/" + RuntimeRevision + "/wasm/forma.wasm"
const RuntimeFilename = "node-craft.wasm"
const MaxRuntimeBytes = 2 << 20
const MaxRecipeBytes = meshasset.MaxRecipeBytes
const MaxResultBytes = 8 << 20
const MemoryPages = 2048 // 128 MiB; guest linear memory only.

func VerifyRuntime(b []byte) error {
	if len(b) == 0 || len(b) > MaxRuntimeBytes {
		return fmt.Errorf("node appearance runtime has invalid size")
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != RuntimeSHA256 {
		return fmt.Errorf("node appearance runtime integrity check failed")
	}
	return nil
}
