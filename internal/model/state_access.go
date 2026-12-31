package isotopo

// Internal accessors preserve private bookkeeping on public structures.
// Returned pointers retain the existing read/write and aliasing semantics.

func ReadingMark(p *CompositePart) *bool                     { return &p.readingMark }
func NoReadingMark(p *CompositePart) *bool                   { return &p.iconOmitted }
func CompositePartInferredCard(value *CompositePart) *bool   { return &value.inferredCard }
func CompositePartStyleGenerated(value *CompositePart) *bool { return &value.styleGenerated }

func ConnectorStrokeGenerated(value *Connector) *bool { return &value.strokeGenerated }

func CompositePartIsSubstrate(value *CompositePart) *bool { return &value.isSubstrate }

func CompositePartGroupLabel(value *CompositePart) *bool { return &value.groupLabel }

func CompositePartLabelFor(value *CompositePart) *string { return &value.labelFor }

func WithCompositePartState(p *CompositePart, groupLabel, styleGenerated, isSubstrate bool, labelFor string) *CompositePart {
	p.groupLabel, p.styleGenerated, p.isSubstrate, p.labelFor = groupLabel, styleGenerated, isSubstrate, labelFor
	return p
}
