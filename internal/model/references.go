package isotopo

import (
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
