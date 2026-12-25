package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/playback"
	"github.com/NexusFox88/iso-topology/internal/motion"
)

// Studio does not write the score into project YAML. A motion draft and its
// project are delivered as separate editable files in the same ZIP.
type motionRequest struct {
	Organize *motion.SceneEdit `json:"organize"`
	Project  json.RawMessage   `json:"project"`
	Score    string            `json:"score"`
	Options  playback.Options  `json:"options"`
	Add      *motion.Track     `json:"add"`
	Change   *motion.HoldEdit  `json:"change"`
	Revision string            `json:"revision"`
	Download bool              `json:"download"`
}

// JSON.stringify removes the indentation and trailing newline from a project.
// Restore the served bytes for a score-only download, never for a preview.
// Compare serialized tokens rather than decoded structs so we cannot bring
// back dropped fields, round numbers, or replace an unsaved edit.
func motionProjectBytes(path string, submitted []byte) []byte {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > studioSourceLimit {
		return submitted
	}
	f, err := os.Open(path)
	if err != nil {
		return submitted
	}
	defer f.Close()
	original, err := io.ReadAll(io.LimitReader(f, studioSourceLimit+1))
	if err != nil || len(original) > studioSourceLimit {
		return submitted
	}
	var compact, escaped bytes.Buffer
	if json.Compact(&compact, original) != nil {
		return submitted
	}
	if bytes.Equal(compact.Bytes(), submitted) {
		return original
	}
	// Go's project writer also escapes HTML characters in source text.
	json.HTMLEscape(&escaped, submitted)
	if bytes.Equal(compact.Bytes(), escaped.Bytes()) {
		return original
	}
	return submitted
}

func studioMotion(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Cache-Control", "no-store")
	if strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		http.Error(w, "expected application/json", 415)
		return
	}
	var req motionRequest
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, studioSourceLimit+2*motion.MaxSize))
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid motion request", 400)
		return
	}
	if len(req.Options.Frames) > 0 {
		http.Error(w, "choose a scene and projection", 400)
		return
	}
	project, err := iso.ParseDesignProject(req.Project)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	doc, err := iso.LoadInput(r.Context(), project.Format, []byte(project.Source), iso.LayoutDagre)
	if err != nil || doc.Scene() == nil {
		http.Error(w, "cannot load project", 422)
		return
	}
	type link struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	edges := []link{}
	for _, c := range doc.Scene().Connectors {
		edges = append(edges, link{c.From, c.To})
	}
	w.Header().Set("Content-Type", "application/json")
	if req.Score == "" && req.Organize == nil && req.Add == nil && req.Change == nil && !req.Download {
		json.NewEncoder(w).Encode(map[string]any{"edges": edges})
		return
	}
	score := []byte(req.Score)
	parsed, err := motion.Parse(score)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	if req.Options.Scene == "" {
		req.Options.Scene = parsed.Scenes[0].ID
	}
	req.Options.Version = versionString()
	revision := func(score []byte) string {
		return playback.Hash([]byte(fmt.Sprintf("%s:%s:%q:%q:%q", playback.Hash(req.Project), playback.Hash(score), req.Options.Scene, req.Options.Projection, req.Options.Version)))
	}
	if (req.Download || req.Change != nil || req.Add != nil || req.Organize != nil) && req.Revision != revision(score) {
		http.Error(w, "Preview this revision before editing or downloading.", 409)
		return
	}
	if req.Organize != nil {
		if req.Download || req.Add != nil || req.Change != nil {
			http.Error(w, "preview one change at a time", 400)
			return
		}
		score, req.Options.Scene, err = motion.EditScene(score, req.Options.Scene, *req.Organize)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	if req.Add != nil {
		if req.Download || req.Change != nil {
			http.Error(w, "preview one change at a time", 400)
			return
		}
		before, err := playback.Prepare(r.Context(), req.Project, score, req.Options)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
		score, err = motion.AddTrack(score, before.Report.Timeline, *req.Add)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	if req.Change != nil {
		if req.Download {
			http.Error(w, "preview the change first", 400)
			return
		}
		score, _, err = motion.EditHold(score, req.Options.Scene, *req.Change)
		if err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	data := req.Project
	if req.Download {
		data = motionProjectBytes(path, data)
	}
	out, err := playback.Prepare(r.Context(), data, score, req.Options)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	if err := out.Export(r.Context(), nil); err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	if req.Download {
		zip, err := bundleArchive(out.Files)
		if err != nil {
			http.Error(w, "could not produce ZIP", 500)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="motion.zip"`)
		w.Write(zip)
		return
	}
	parsed, _ = motion.Parse(score)
	json.NewEncoder(w).Encode(map[string]any{"revision": revision(score), "edges": edges, "score": string(score), "scenes": parsed.Scenes, "timeline": out.Report.Timeline, "svg": string(out.Files["diagram.motion.svg"])})
}
