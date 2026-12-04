package svgdoc

import (
	"math"
	"testing"
)

func TestSubmittedTypographyScale(t *testing.T) {
	svg := `<svg viewBox="0 0 1000 500"><defs><text font-size="1">Definition</text></defs><g id="node" transform="translate(10 20) scale(2)"><text font-size="16" transform="matrix(.8660254 .5 -.8660254 .5 0 0)">Tilted</text><text style="font-size: 12px" transform="rotate(30)">Upright</text></g><text font-size="9" display="none">Hidden</text></svg>`
	got, err := InspectTypographyScale(svg)
	if err != nil {
		t.Fatal(err)
	}
	if got.Width != 1000 || len(got.Text) != 2 || got.Unmeasured != 0 {
		t.Fatalf("wrong observation: %+v", got)
	}
	if math.Abs(got.Text[0].ProjectedEm-16*math.Sqrt(2)) > 1e-5 || math.Abs(got.Text[1].ProjectedEm-24) > 1e-5 || got.Text[0].ID != "node" {
		t.Fatalf("wrong projected size: %+v", got.Text)
	}
}

func TestSubmittedTypographyUnknownAndInherited(t *testing.T) {
	svg := `<svg viewBox="0 0 100 100" font-size="20"><g transform="scale(0.5 2)"><text>Inherited</text></g><text transform="perspective(3)">Unknown</text><text font-size="2em">Relative</text><text><tspan>Nested</tspan></text><text textLength="100">Adjusted</text></svg>`
	got, err := InspectTypographyScale(svg)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Text) != 1 || got.Text[0].ProjectedEm != 10 || got.Unmeasured != 4 {
		t.Fatalf("unsupported typography hidden: %+v", got)
	}
}

func TestSubmittedTransformRejectsPartialParse(t *testing.T) {
	for _, s := range []string{"scale(2) junk", "garbage scale(1)", "matrix(1 0 NaN 1 0 0)", "scale(2)rotate(bad)", "translate()"} {
		if _, ok := textTransform(s); ok {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestSubmittedTypographyCSSAndOverflow(t *testing.T) {
	for _, svg := range []string{
		`<svg viewBox="0 0 100 100"><text font-size="20">Text</text><style>text {font-size: 2px}</style></svg>`,
		`<svg viewBox="0 0 100 100"><text font-size="20" style="font: 12px serif">Text</text></svg>`,
		`<svg viewBox="0 0 100 100"><text font-size="1e308" transform="scale(2)">Text</text></svg>`,
	} {
		got, err := InspectTypographyScale(svg)
		if err != nil || got.Unmeasured != 1 || len(got.Text) != 0 {
			t.Fatalf("unsupported metrics reported complete: %+v %v", got, err)
		}
	}
	got, err := InspectTypographyScale(`<svg viewBox="0 0 100 100"><g visibility="hidden" fill="none"><text visibility="visible" fill="red" font-size="20">Visible</text></g></svg>`)
	if err != nil || len(got.Text) != 1 {
		t.Fatal("child visibility/fill override lost", err)
	}
}
