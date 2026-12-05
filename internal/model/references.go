package isotopo

import (
	"strconv"
	"strings"
)

// EdgeEndpointBase reduces a connector endpoint ref to the part id it must
// match: strips a ".anchor" suffix and a "~N" stack-instance suffix.
func EdgeEndpointBase(ref string) string {
	id := ConnectorTarget(ref)
	if i := strings.IndexByte(id, '~'); i > 0 {
		id = id[:i]
	}
	return id
}

// SplitConnectorRef accepts a quoted node ID when the ID itself contains dots.
// Legacy unquoted id.anchor references retain their original interpretation.
func SplitConnectorRef(ref string) (id, anchor string, explicit bool) {
	if strings.HasPrefix(ref, `"`) {
		if prefix, err := strconv.QuotedPrefix(ref); err == nil {
			if value, err := strconv.Unquote(prefix); err == nil {
				rest := ref[len(prefix):]
				if rest == "" {
					return value, "", false
				}
				if strings.HasPrefix(rest, ".") {
					return value, rest[1:], true
				}
			}
		}
	}
	id, anchor, explicit = strings.Cut(ref, ".")
	return
}

func ConnectorRef(id, anchor string) string {
	if strings.ContainsAny(id, ".\"") {
		id = strconv.Quote(id)
	}
	if anchor != "" {
		return id + "." + anchor
	}
	return id
}
