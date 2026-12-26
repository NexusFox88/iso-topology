package editing

import (
	"regexp"
	"strconv"
	"strings"
)

// PreservePlainLabel keeps a block-style, unquoted caption in a text-host
// patch. Only touch a single existing scalar in place. Flow collections,
// typed values, comments and YAML punctuation keep the encoder's output.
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
	for i, line := range next {
		if old[i] == line {
			continue
		}
		if strings.TrimSpace(line) != "label: "+strconv.Quote(label) {
			continue
		}
		prefix := line[:len(line)-len(strings.TrimLeft(line, " "))] + "label: "
		if at >= 0 || !strings.HasPrefix(old[i], prefix) || !plainCaption.MatchString(strings.TrimSuffix(old[i][len(prefix):], "\r")) {
			return edited
		}
		at = i
	}
	if at < 0 {
		return edited
	}
	next[at] = strings.Replace(next[at], strconv.Quote(label), label, 1)
	return []byte(strings.Join(next, "\n"))
}

var plainCaption = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ·_./-]+$`)
