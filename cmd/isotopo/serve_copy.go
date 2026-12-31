package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
	"github.com/NexusFox88/iso-topology/internal/editing"
)

// Copies are new, complete sibling files. No operation changes the server's
// existing binding. In particular, never rename over a concurrently created file.
func studioCopy(original string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
			http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
			return
		}
		var body struct {
			Name    string          `json:"name"`
			Project json.RawMessage `json:"project"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, studioSourceLimit))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF || !copyName(body.Name) {
			http.Error(w, "choose a new file name ending in .isotopo.json in this folder", 400)
			return
		}
		p, err := iso.ParseDesignProject(body.Project)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		source, err := editing.PortableServiceSource(p.Format, []byte(p.Source))
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		p.Source = string(source)
		doc, err := loadDocument(p.Format, source)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		result, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
		if err != nil || result.Scene.SVG == "" || len(result.Scene.Errors) > 0 {
			http.Error(w, "cannot reopen this project", 422)
			return
		}
		data, err := json.MarshalIndent(p, "", "  ")
		if err == nil {
			var c *delivery.Contract
			c, err = delivery.ProjectContract(body.Project)
			if err == nil {
				data, err = delivery.WithContract(data, c)
			}
		}
		if err != nil {
			http.Error(w, "invalid project", 422)
			return
		}
		if r.Context().Err() != nil {
			return
		}
		dest := filepath.Join(filepath.Dir(original), body.Name)
		if filepath.Clean(dest) == filepath.Clean(original) {
			http.Error(w, "choose a different file name", http.StatusConflict)
			return
		}
		err = publishNewCopy(dest, data)
		if errors.Is(err, os.ErrExist) {
			http.Error(w, "file already exists", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, "could not create the copy here; download a project file instead", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"name": body.Name})
	}
}

func copyName(name string) bool {
	return filepath.IsLocal(name) && filepath.Base(name) == name && !strings.HasPrefix(name, ".") &&
		name == strings.TrimSpace(name) && !strings.ContainsAny(name, "/\\:\x00\n\r") && isStudioProject(name)
}

func publishNewCopy(dest string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(dest), ".isotopo-copy-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Link(f.Name(), dest)
}
