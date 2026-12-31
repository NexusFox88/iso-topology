package main

import (
	"net/http"
	"strings"

	"github.com/NexusFox88/iso-topology/integrations/trace"
	"github.com/NexusFox88/iso-topology/studio"
)

// The browser reads trace files. The local renderer sees only the derived
// drawing, through its existing preview endpoint.
func traceModules(mux *http.ServeMux) {
	for _, name := range []string{"input.js", "hops.js", "projection.js", "report.js", "trace-import.js", "trace-import.css"} {
		assets := trace.Files
		if strings.HasPrefix(name, "trace-import.") {
			assets = studio.Assets
		}
		mux.HandleFunc("GET /trace/"+name, func(w http.ResponseWriter, r *http.Request) {
			b, err := assets.ReadFile(name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			typ := "text/javascript"
			if strings.HasSuffix(name, ".css") {
				typ = "text/css"
			}
			w.Header().Set("Content-Type", typ+"; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(b)
		})
	}
}

const traceHead = `<link rel="stylesheet" href="/trace/trace-import.css"><script type="module" src="/trace/trace-import.js"></script>`
