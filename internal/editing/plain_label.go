package editing

import (
	"regexp"
	"strconv"
	"strings"
)

// PreservePlainLabel keeps a block-style, unquoted caption in a text-host
// patch. Only touch a single existing scalar in place. Flow collections,
// typed values and YAML punctuation keep the encoder's output.
func PreservePlainLabel(original string, edited []byte, op EditOp) []byte {
	if op.Kind != "set-field" || !plainCaption.MatchString(op.Fields["label"]) {
		return edited
	}
	label := op.Fields["label"]
	if strings.TrimSpace(label) != label || !strings.Contains(label, " ") {
		return edited
	}
	old, next := strings.Split(original, "\n"), strings.Split(string(edited), "\n")
	if len(old) != len(next) {
		return edited
	}
	at := -1
	quoted := strconv.Quote(label)
	for i, line := range next {
		if old[i] == line {
			continue
		}
		prefix, suffix, found := strings.Cut(line, quoted)
		if !found || strings.TrimSpace(prefix) != "label:" {
			continue
		}
		if tail := strings.TrimSpace(suffix); tail != "" && !strings.HasPrefix(tail, "#") {
			continue
		}
		// Only strip quotes if both the indentation and any comment are
		// identical and the previous caption was also plain.
		previous, ok := strings.CutPrefix(old[i], prefix)
		previous, sameTail := strings.CutSuffix(previous, suffix)
		if at >= 0 || !ok || !sameTail || !plainCaption.MatchString(previous) {
			return edited
		}
		at = i
	}
	if at < 0 {
		return edited
	}
	next[at] = strings.Replace(next[at], quoted, label, 1)
	return []byte(strings.Join(next, "\n"))
}

var plainCaption = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ·_./-]+$`)
