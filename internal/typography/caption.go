package typography

import (
	"strings"
	"unicode"
)

// DivideCaption splits only at word boundaries or between Han characters.
// Keep paired qualifiers intact and never truncate a token.
func DivideCaption(text string) []string {
	line := []rune(text)
	best := len(line)
	index := -1
	for i := 1; i < len(line); i++ {
		if line[i] != '（' && line[i] != '(' && !unicode.IsSpace(line[i]) && !(unicode.Is(unicode.Han, line[i-1]) && unicode.Is(unicode.Han, line[i])) {
			continue
		}
		score := max(i, len(line)-i)
		if strings.ContainsAny(string(line[:i]), "（(") {
			continue
		}
		if score < best {
			index, best = i, score
		}
	}
	if index < 0 {
		return nil
	}
	a, b := strings.TrimSpace(string(line[:index])), strings.TrimSpace(string(line[index:]))
	if a == "" || b == "" {
		return nil
	}
	return []string{a, b}
}
