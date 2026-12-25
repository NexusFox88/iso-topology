package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/cmd/internal/handoff"
	"github.com/NexusFox88/iso-topology/cmd/internal/playback"
	"github.com/NexusFox88/iso-topology/internal/motion"
)

const motionUsage = "isotopo motion changes <before> <after> <directory> [--expect policy.json] [--json]\n  isotopo motion validate|export <project.isotopo.json> <story.motion.yaml> [directory] [--scene ID] [--projection iso|top] [--frames 150,350] [--video mp4|gif [--size 1920x1080] [--fps 30] [--cover 150] [--background #RRGGBB] [--captions] [--loop]] [--json]"

func motionCommand(args []string, w io.Writer) (int, error) {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(w, motionUsage)
		return 0, nil
	}
	action := args[0]
	args = args[1:]
	opts := playback.Options{Version: versionString()}
	var files []string
	structured := false
	var video playback.Video
	var policyPath string
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		switch arg {
		case "--help", "-h":
			fmt.Fprintln(w, motionUsage)
			return 0, nil
		case "--json":
			structured = true
		case "--captions":
			video.Captions = true
		case "--loop":
			video.Loop = true
		case "--expect", "--projection", "--scene", "--frames", "--size", "--video", "--fps", "--background", "--cover":
			if len(args) == 0 {
				return 2, fmt.Errorf("missing value for %s", arg)
			}
			value := args[0]
			args = args[1:]
			switch arg {
			case "--expect":
				policyPath = value
			case "--video":
				video.Format = value
			case "--background":
				video.Background = value
			case "--fps", "--cover":
				n, err := strconv.Atoi(value)
				if err != nil || n < 0 || arg == "--fps" && n == 0 {
					return 2, fmt.Errorf("invalid %s", arg)
				}
				if arg == "--fps" {
					video.FPS = n
				} else {
					video.Cover = n
				}
			case "--size":
				w, h, _ := strings.Cut(value, "x")
				video.Width, _ = strconv.Atoi(w)
				video.Height, _ = strconv.Atoi(h)
				if video.Width <= 0 || video.Height <= 0 {
					return 2, fmt.Errorf("choose WIDTHxHEIGHT")
				}
			case "--projection":
				opts.Projection = value
			case "--scene":
				opts.Scene = value
			case "--frames":
				for _, raw := range strings.Split(value, ",") {
					ms, err := strconv.Atoi(raw)
					if err != nil || ms < 0 {
						return 2, fmt.Errorf("invalid frame %q", raw)
					}
					opts.Frames = append(opts.Frames, ms)
				}
			}
		default:
			if strings.HasPrefix(arg, "-") {
				return 2, fmt.Errorf("unknown option %q", arg)
			}
			files = append(files, arg)
		}
	}
	if !(action == "validate" && len(files) == 2 || (action == "export" || action == "changes") && len(files) == 3) {
		return 2, errors.New(motionUsage)
	}
	project, err := os.ReadFile(files[0])
	if err != nil {
		return 2, err
	}
	score, err := os.ReadFile(files[1])
	if err != nil {
		return 2, err
	}
	if video != (playback.Video{}) && (video.Format == "" || (action != "export" && action != "changes")) {
		return 2, fmt.Errorf("video options require export and --video mp4 or gif")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var out *playback.Output
	if action == "changes" {
		if opts.Scene != "" || opts.Projection != "" || len(opts.Frames) > 0 {
			return 2, fmt.Errorf("changes uses both isometric revisions")
		}
		var policy []byte
		if policyPath != "" {
			policy, err = os.ReadFile(policyPath)
			if err != nil {
				return 2, err
			}
		}
		out, err = playback.Changes(ctx, project, score, policy, opts.Version)
	} else {
		if policyPath != "" {
			return 2, fmt.Errorf("--expect requires changes")
		}
		out, err = playback.Prepare(ctx, project, score, opts)
	}
	if err == nil && action == "export" {
		err = out.Export(ctx, opts.Frames)
	}
	if err == nil && video.Format != "" {
		if err = video.Settings(out); err == nil {
			if err = video.Encode(ctx, out, os.Stderr); err != nil {
				if structured {
					if e := json.NewEncoder(w).Encode(map[string]string{"error": err.Error()}); e != nil {
						return 2, e
					}
					return 2, nil
				}
				return 2, err
			}
		}
	}
	if err != nil {
		if structured {
			var diagnostic motion.Diagnostic
			if !errors.As(err, &diagnostic) {
				diagnostic = motion.Diagnostic{Field: "project", Reason: err.Error(), Suggestion: "Check the project and export options"}
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"error": diagnostic}); err != nil {
				return 2, err
			}
			return 1, nil
		}
		return 1, err
	}
	if action == "export" || action == "changes" {
		if err := ctx.Err(); err != nil {
			return 2, err
		}
		bundle := handoff.Bundle{Files: out.Files}
		if err := bundle.Write(files[2]); err != nil {
			return 2, err
		}
	}
	if structured {
		if err := json.NewEncoder(w).Encode(out.Report); err != nil {
			return 2, err
		}
	} else {
		t := out.Report.Timeline
		fmt.Fprintf(w, "%s · %s · %d ms\n", t.Title, t.Projection, t.Duration)
		for _, e := range t.Events {
			fmt.Fprintf(w, "%6d → %6d ms  %s  %s\n", e.Start, e.End, e.Track, e.Caption)
		}
		for _, fallback := range t.Fallbacks {
			fmt.Fprintln(w, fallback)
		}
	}
	return 0, nil
}
