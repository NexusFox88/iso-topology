package playback

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/render"
)

func TestVideo(t *testing.T) {
	drawing, err := render.InspectMotion(`<svg width="100" height="200" viewBox="0 0 100 200"><rect data-layer="canvas-bg" fill="#F6F5ED"/><g data-part-id="worker"><rect width="10" height="5" fill="#fff"/></g></svg>`, nil)
	if err != nil {
		t.Fatal(err)
	}
	event := motion.Event{Track: "job", Node: "worker", Face: "top", Color: "#336699", Start: 1, End: 10, Until: 23, Caption: "ready & waiting"}
	out := &Output{Report: Report{Timeline: motion.Timeline{Duration: 6000, Events: []motion.Event{event}}}, Drawing: drawing}
	for _, v := range []Video{{Format: "gif", FPS: 30}, {Format: "mp4", Width: 1325, Height: 488}, {Format: "mp4", Loop: true}, {Format: "mp4", Cover: 6000}, {Format: "mp4", Background: "red"}, {Format: "pdf"}} {
		if v.Settings(out) == nil {
			t.Error(v)
		}
	}
	v := Video{Format: "mp4", Captions: true}
	if err := v.Settings(out); err != nil || v.frames(out.Report.Timeline) != 180 || v.Background != "#F6F5ED" {
		t.Fatal(v, err)
	}
	frame, err := v.canvas(out, 5)
	if err != nil || !strings.Contains(frame, "ready &amp; waiting") || !strings.Contains(frame, `width="1920" height="1080"`) {
		t.Fatal(frame, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := v.Encode(ctx, out, io.Discard); err != context.Canceled {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := v.Encode(context.Background(), out, io.Discard); err == nil || len(out.Files) > 0 {
		t.Fatal(err)
	}
}
