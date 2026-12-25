package main

import (
	"encoding/json"
	"os"

	"github.com/NexusFox88/iso-topology/internal/motion"
)

func writeMotionSchema() error {
	type field = map[string]any
	object := func(required []string, properties field) field {
		return field{"type": "object", "additionalProperties": false, "required": required, "properties": properties}
	}
	seq := func(name string, count int) field {
		return field{"type": "array", "minItems": 1, "maxItems": count, "items": field{"$ref": "#/$defs/" + name}}
	}
	number := func(lo, hi int) field { return field{"type": "integer", "minimum": lo, "maximum": hi} }
	text := field{"type": "string", "minLength": 1, "maxLength": 240, "pattern": `\S`}
	name := field{"type": "string", "pattern": "^[A-Za-z][A-Za-z0-9_-]{0,47}$"}
	ref := field{"type": "string", "minLength": 1}
	color := field{"type": "string", "pattern": "^#[A-Fa-f0-9]{6}$"}
	step := object([]string{"caption"}, field{
		"lift": number(0, 800), "from_pct": number(0, 100), "to_pct": number(0, 100), "state": field{"enum": motion.States()},
		"result": field{"enum": []string{"ok", "retry", "failed"}}, "from": ref, "to": ref, "node": ref, "duration_ms": number(1, 120000), "speed": number(1, 5000), "hold_ms": number(0, 120000),
		"chapter": text, "caption": text, "color": color, "face": field{"enum": []string{"top", "left", "right"}},
	})
	required := func(keys ...string) field { return field{"required": keys} }
	step["oneOf"] = []field{required("duration_ms"), required("speed")}
	track := object([]string{"id", "effect", "steps"}, field{
		"wait_for": field{"type": "array", "items": name, "uniqueItems": true, "maxItems": 31}, "timeout_ms": number(1, 120000),
		"batch": number(1, 12), "spacing_ms": number(1, 10000), "tail_ms": number(0, 500),
		"id": name, "start_ms": number(0, 119999), "size": number(4, 48), "color": color, "steps": seq("step", 128), "effect": field{"enum": motion.Effects()},
	})
	items := func(need []string, exclude ...string) field {
		var forbidden []field
		for _, k := range exclude {
			forbidden = append(forbidden, required(k))
		}
		return field{"properties": field{"steps": field{"items": field{"required": need, "not": field{"anyOf": forbidden}}}}}
	}
	track["if"] = field{"properties": field{"effect": field{"enum": motion.NodeEffects()}}}
	track["then"] = items([]string{"node", "duration_ms"}, "from", "to", "speed")
	track["else"] = items([]string{"from", "to"}, "node")
	scene := object([]string{"id", "title", "summary", "duration_ms", "tracks"}, field{
		"id": name, "title": text, "summary": text, "projection": field{"enum": []string{"iso", "top"}}, "duration_ms": number(200, 120000),
		"repeat": number(-1, 100), "tracks": seq("track", 32),
	})
	schema := object([]string{"version", "scenes"}, field{"version": field{"const": 1}, "scenes": seq("scene", 16)})
	schema["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	schema["title"] = "iso-topology motion score v1"
	schema["$defs"] = field{"scene": scene, "track": track, "step": step}
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("docs/agent/schema/motion.schema.json", append(data, '\n'), 0644)
}
