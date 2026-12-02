package svgdoc

import (
	"strings"
)

func EscAttr(s string) string {
	s = EscapeXML(s) // strips XML-invalid control chars + escapes & < >
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}

func PlanEsc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}
