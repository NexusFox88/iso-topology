package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
)

type studioDesignKey struct{}

func studioDesignOptions(r *http.Request) *iso.DesignOptions {
	options, _ := r.Context().Value(studioDesignKey{}).(*iso.DesignOptions)
	return options
}
func isStudioProject(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), ".isotopo.json")
}

// Project requests carry their own source and history. There is no mutable
// authoritative server-side layout state; parallel previews cannot contaminate
// one another. Field reads may reuse an exact source/state snapshot of a drawing.
func studioProjectRequests(next http.Handler, format string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path == "/api/privacy" || r.URL.Path == "/api/project-copy" || r.URL.Path == "/api/project-delivery" || r.URL.Path == "/api/motion" || r.URL.Path == "/api/bundle" || r.URL.Path == "/api/review" || r.URL.Path == "/api/appearance" || r.URL.Path == "/api/service-pack" || r.URL.Path == "/api/component" {
			next.ServeHTTP(w, r)
			return
		}
		if f := r.URL.Query().Get("format"); f != "" && f != format {
			http.Error(w, "project source format cannot be changed by a preview", 400)
			return
		}
		var request struct {
			Purpose  string           `json:"purpose"`
			Source   string           `json:"source"`
			Previous *iso.LayoutState `json:"previous"`
			Readable bool             `json:"readable"`
			Reflow   bool             `json:"reflow"`
			Width    float64          `json:"width"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, studioSourceLimit))
		if err := decoder.Decode(&request); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			http.Error(w, "expected one project request", 400)
			return
		}
		if request.Previous == nil {
			http.Error(w, "project request requires layout state", 400)
			return
		}
		options := &iso.DesignOptions{Previous: request.Previous, Reflow: request.Reflow, Width: request.Width, Purpose: request.Purpose}
		if request.Readable {
			if err := editing.RequestReadingGrid(options); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		r = r.WithContext(context.WithValue(r.Context(), studioDesignKey{}, options))
		r.Body = io.NopCloser(bytes.NewBufferString(request.Source))
		next.ServeHTTP(w, r)
	})
}

func readStudioSource(path string) ([]byte, *iso.DesignOptions, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	return decodeStudioSource(path, data)
}

func decodeStudioSource(path string, data []byte) ([]byte, *iso.DesignOptions, error) {
	if !isStudioProject(path) {
		return data, nil, nil
	}
	p, err := iso.ParseDesignProject(data)
	if err != nil {
		return nil, nil, err
	}
	return []byte(p.Source), &iso.DesignOptions{Previous: &p.State}, nil
}

// Build the exact bytes before checking the on-disk revision. Layout may take
// longer than an external editor needs to save another version.
func designStudioState(format string, source []byte, options iso.DesignOptions) (iso.LayoutState, error) {
	doc, err := loadDocument(format, source)
	if err != nil {
		return iso.LayoutState{}, err
	}
	design, err := iso.DesignScene(doc, editing.NewProjectOptions(doc, options))
	if err != nil {
		return iso.LayoutState{}, err
	}
	return design.State, nil
}

func encodeStudioProject(format string, source []byte, state iso.LayoutState) ([]byte, error) {
	source, err := editing.PortableServiceSource(format, source)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(iso.DesignProject{Version: 1, Format: format, Source: string(source), State: state}, "", "  ")
}

func atomicStudioWrite(path string, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".isotopo-save-*")
	if err != nil {
		return err
	}
	temp := file.Name()
	defer os.Remove(temp)
	if err = file.Chmod(info.Mode().Perm()); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(temp, path); err != nil {
		return fmt.Errorf("save project: %w", err)
	}
	return nil
}
