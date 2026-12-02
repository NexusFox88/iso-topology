package routing

// Internal accessors preserve private bookkeeping fields on public structures.
// Their pointers retain the original field's read/write and aliasing semantics.
func IsoRouteCrowdingInk(value *IsoRouteCrowding) *map[int]isoCrowdingInk { return &value.ink }
