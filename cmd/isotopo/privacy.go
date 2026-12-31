package main

import (
	"encoding/json"
	"net"
	"net/http"
	"sync"

	"github.com/NexusFox88/iso-topology/cmd/internal/telemetry"
)

func browserBlock(r *http.Request) string {
	for _, h := range []string{"DNT", "Sec-GPC"} {
		if r.Header.Get(h) == "1" {
			return h
		}
	}
	return ""
}

// A project may run on a different origin from the rest of the user's tools.
// Do not let a remote site (including a rebound hostname) set account preferences.
func studioPrivacy() http.Handler {
	var opened sync.Once
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback()) || r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "Local Studio only", http.StatusForbidden)
			return
		}
		first := false
		signal := browserBlock(r)
		switch r.Header.Get("X-Isotopo-Privacy") {
		case "status":
		case "open":
			if signal == "" {
				opened.Do(func() {
					first = telemetry.StartDefault(nil)
					if !first {
						telemetry.Record("studio", "open", "ok", versionString())
					}
				})
			}
		case "enable", "disable":
			enable := r.Header.Get("X-Isotopo-Privacy") == "enable"
			if enable && (signal != "" || telemetry.Status().Blocked != "") {
				http.Error(w, "Reporting blocked", http.StatusForbidden)
				return
			}
			if telemetry.SetEnabled(enable) != nil {
				http.Error(w, "Cannot update local preference", http.StatusInternalServerError)
				return
			}
		default:
			http.Error(w, "Invalid privacy action", http.StatusBadRequest)
			return
		}
		pref := telemetry.Status()
		if signal != "" {
			pref.Blocked = signal
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			telemetry.Preference
			First bool `json:"first"`
		}{pref, first})
	}))
}
