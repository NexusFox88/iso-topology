package playback

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/raster"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

// Video is an opt-in local export. Preview, Studio and MCP never launch
// external encoders. A video represents one traversal of the scene.
type Video struct {
	captionRows int
	Format      string `json:"format"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	FPS         int    `json:"fps"`
	Background  string `json:"background"`
	Captions    bool   `json:"captions"`
	Loop        bool   `json:"loop"`
	Cover       int    `json:"cover_ms"`
}

var paint = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)
var paper = regexp.MustCompile(`<rect data-layer="canvas-bg"[^>]* fill="(#[a-fA-F0-9]{6})"`)
var dimensions = regexp.MustCompile(` (width|height)="[^"]*"`)

func (v *Video) Settings(out *Output) error {
	if v.Format != "gif" && v.Format != "mp4" {
		return fmt.Errorf("choose mp4 or gif")
	}
	if v.Width == 0 && v.Height == 0 {
		v.Width, v.Height = 1920, 1080
		if v.Format == "gif" {
			v.Width, v.Height = 800, 450
		}
	}
	if v.FPS == 0 {
		v.FPS = 30
		if v.Format == "gif" {
			v.FPS = 10
		}
	}
	if v.Width < 320 || v.Width > 3840 || v.Height < 180 || v.Height > 2160 || v.Width%2 != 0 || v.Height%2 != 0 {
		return fmt.Errorf("choose even dimensions from 320x180 to 3840x2160")
	}
	if v.FPS < 1 || v.FPS > 60 {
		return fmt.Errorf("choose 1–60 fps")
	}
	if v.Format == "gif" && (100%v.FPS != 0 || v.Width > 1280 || v.Height > 720) {
		return fmt.Errorf("GIF requires at most 1280x720 and a rate dividing 100, such as 10, 20 or 25")
	}
	if v.Loop && v.Format != "gif" {
		return fmt.Errorf("only GIF supports looping")
	}
	if v.Cover < 0 || v.Cover >= out.Report.Timeline.Duration {
		return fmt.Errorf("cover outside scene")
	}
	if v.Background == "" {
		v.Background = "#FFFFFF"
		if match := paper.FindStringSubmatch(out.Drawing.SVG); match != nil {
			v.Background = match[1]
		}
	}
	if !paint.MatchString(v.Background) {
		return fmt.Errorf("background requires #RRGGBB")
	}
	if v.Captions {
		// A caption can appear at an arrival or when an attempt resolves.
		// Fix the gutter for the whole movie so parallel tracks never pan it.
		v.captionRows = 2
		for _, e := range out.Report.Timeline.Events {
			for _, at := range []int{e.Start, e.End} {
				v.captionRows = max(v.captionRows, len(videoCaptions(out.Report.Timeline, at)))
			}
		}
		if v.captionRows > 4 || v.gutter() > v.Height/3 {
			return fmt.Errorf("captions would crowd the drawing, shorten overlapping tracks or omit --captions")
		}
	}
	if v.frames(out.Report.Timeline) > 3600 {
		return fmt.Errorf("limit video to 3600 frames")
	}
	return nil
}
func (v Video) frames(t motion.Timeline) int { return (t.Duration*v.FPS + 999) / 1000 }

func (v Video) gutter() int {
	return max(12, v.Height/36) * (2 + 3*max(2, v.captionRows)) / 2
}

func videoCaptions(t motion.Timeline, at int) []string {
	seen := map[string]bool{}
	var lines []string
	for _, e := range t.Events {
		if e.Start <= at && at < e.Until {

			label := e.Caption
			if e.Attempt > 0 && at < e.End {
				label = fmt.Sprintf("Sending attempt %d…", e.Attempt)
			}
			if !seen[label] {
				lines = append(lines, label)
				seen[label] = true
			}
		}
	}

	return lines
}

func (v Video) canvas(out *Output, at int) (string, error) {
	t := out.Report.Timeline
	svg, err := out.Drawing.Frame(t, at)
	if err != nil {
		return "", err
	}
	var caption string
	height := v.Height
	if v.Captions {
		lines := videoCaptions(t, at)
		size := max(12, v.Height/36)
		height -= v.gutter()
		for i, line := range lines {
			if len([]rune(line))*size > v.Width*3/2 {
				return "", fmt.Errorf("caption too long at %d ms, shorten it or widen the video", at)
			}
			caption += fmt.Sprintf(`<text x="%d" y="%d" font-family="sans-serif" font-size="%d" fill="#FFFFFF" text-anchor="middle">%s</text>`, v.Width/2, height+size*(3+i*3)/2, size, html.EscapeString(line))
		}
	}
	i := strings.IndexByte(svg, '>')
	root := dimensions.ReplaceAllString(svg[:i], "")
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d"><rect width="100%%" height="100%%" fill="#15171B"/><rect width="100%%" height="%d" fill="%s"/>%s width="%d" height="%d"%s%s</svg>`, v.Width, v.Height, height, v.Background, root, v.Width, height, svg[i:], caption), nil
}

func (v Video) Encode(ctx context.Context, out *Output, log io.Writer) error {
	if err := v.Settings(out); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, exe := range []string{"resvg", "ffmpeg"} {
		if _, err := exec.LookPath(exe); err != nil {
			return fmt.Errorf("video needs %s on PATH. Omit --video to export SVG and HTML", exe)
		}
	}
	work, err := os.MkdirTemp("", "isotopo-video-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	fontArgs, err := raster.ResvgFontArgs(work, textmetrics.FontsInSVG(out.Drawing.SVG))
	if err != nil {
		return err
	}
	fontArgs = append(fontArgs, "-", "-c")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	name := "diagram." + v.Format
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-f", "image2pipe", "-framerate", strconv.Itoa(v.FPS), "-vcodec", "png", "-i", "pipe:0", "-an"}
	frames := v.frames(out.Report.Timeline)
	if v.Format == "mp4" {
		args = append(args, "-vcodec", "libx264", "-pix_fmt", "yuv420p", "-crf", "16", "-movflags", "+faststart")
	} else {
		fmt.Fprintf(log, "GIF · %d frames · %.1f MiB before compression (indexed) · up to 256 colors per frame, gradients may band\n", frames, float64(v.Width*v.Height*frames)/(1<<20))
		loop := "-1"
		if v.Loop {
			loop = "0"
		}
		args = append(args, "-filter_complex", "split[a][b];[a]palettegen=stats_mode=single[p];[b][p]paletteuse=new=1:dither=bayer", "-loop", loop)
	}
	enc := exec.CommandContext(ctx, "ffmpeg", append(args, name)...)
	enc.Dir = work
	var detail bytes.Buffer
	enc.Stderr = &detail
	input, err := enc.StdinPipe()
	if err != nil {
		return err
	}
	if err = enc.Start(); err != nil {
		return err
	}
	render := func(ms int) ([]byte, error) {
		svg, err := v.canvas(out, ms)
		if err != nil {
			return nil, err
		}
		cmd := exec.CommandContext(ctx, "resvg", fontArgs...)
		cmd.Dir = work
		cmd.Stdin = strings.NewReader(svg)
		return cmd.Output()
	}
	for i := 0; i < frames; i++ {
		ms := (i*1000 + v.FPS/2) / v.FPS
		data, e := render(ms)
		if e == nil {
			_, e = input.Write(data)
		}
		if e != nil {
			err = fmt.Errorf("video frame %d: %w", i, e)
			cancel()
			break
		}
	}
	input.Close()
	finished := enc.Wait()
	if err != nil {
		return fmt.Errorf("%w %s", err, detail.String())
	}
	if finished != nil {
		return fmt.Errorf("ffmpeg: %w %s", finished, detail.String())
	}
	path := work + string(os.PathSeparator) + name
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > 128<<20 {
		return fmt.Errorf("video exceeds the 128 MiB delivery limit")
	}
	cover, err := render(v.Cover)
	if err != nil {
		return err
	}
	movie, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out.Files[name], out.Files["cover.png"] = movie, cover
	out.Report.Video = &v
	return out.Seal()
}
