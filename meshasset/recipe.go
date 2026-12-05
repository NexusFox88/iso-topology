package meshasset

import (
	"encoding/hex"
	"fmt"
	"unicode/utf8"
)

const RecipeFormat = "node-craft-v1"
const MaxRecipeBytes = 64 << 10
const MaxRecipeBriefBytes = 4096
const MaxLibraryRecipeBytes = 1 << 20

// RecipeSource is inert authoring metadata, not an instruction to execute code
// when loading a model. The GLB remains the authoritative renderable resource.
// A recorded runtime digest is useful for an explicit rebuild, not an attestation
// that an untrusted project's recipe actually produced its attached geometry.
type RecipeSource struct {
	Format        string `json:"format" yaml:"format"`
	Code          string `json:"code" yaml:"code"`
	RuntimeSHA256 string `json:"runtime_sha256" yaml:"runtime_sha256"`
	Brief         string `json:"brief,omitempty" yaml:"brief,omitempty"`
}

func (s *RecipeSource) validate() error {
	if s == nil {
		return nil
	}
	if s.Format != RecipeFormat {
		return fmt.Errorf("unsupported node recipe format %q", s.Format)
	}
	if len(s.Code) == 0 || len(s.Code) > MaxRecipeBytes || !utf8.ValidString(s.Code) {
		return fmt.Errorf("node recipe must be UTF-8 and between 1 and %d bytes", MaxRecipeBytes)
	}
	if len(s.Brief) > MaxRecipeBriefBytes || !utf8.ValidString(s.Brief) {
		return fmt.Errorf("node recipe brief must be UTF-8 and at most %d bytes", MaxRecipeBriefBytes)
	}
	digest, err := hex.DecodeString(s.RuntimeSHA256)
	if err != nil || len(digest) != 32 || hex.EncodeToString(digest) != s.RuntimeSHA256 {
		return fmt.Errorf("invalid node recipe runtime digest")
	}
	return nil
}

func (s *RecipeSource) byteSize() int {
	if s == nil {
		return 0
	}
	return len(s.Code) + len(s.Brief)
}
