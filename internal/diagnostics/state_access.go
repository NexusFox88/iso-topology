package diagnostics

// Internal accessors preserve private bookkeeping on public structures.
// Returned pointers retain the existing read/write and aliasing semantics.

func BodyOcclusionSep(value *BodyOcclusion) *[2]float64 { return &value.sep }
