package processor

import (
	"strings"
)

var (
	contractions = map[string]bool{
		"t": true, "ll": true, "ve": true, "m": true,
		"s": true, "re": true, "d": true,
	}
	articles = map[string]bool{
		"a": true, "an": true, "the": true,
	}
)

func ProcessQuotes(text string) string {
	var result strings.Builder
	i := 0
	n := len(text)

	for i < n {
		// Handle contractions with possible spaces around apostrophe
		if i+1 < n && text[i] == '\'' {
			// Case: "I' m" or "I 'm" or "I ' m"
			// Look for contraction after apostrophe
			j := i + 1
			// Skip spaces after apostrophe
			for j < n && text[j] == ' ' {
				j++
			}
			if j < n {
				// Check if next character forms a contraction
				contractionEnd := j + 1
				for contractionEnd < n && !isSpaceOrPunctuation(text[contractionEnd]) {
					contractionEnd++
				}
				contraction := text[j:contractionEnd]
				if contractions[contraction] {
					// Now look for spaces before apostrophe
					k := i - 1
					for k >= 0 && text[k] == ' ' {
						k--
					}
					if k >= 0 {
						// Write everything up to the word before apostrophe
						result.WriteString(text[:k+1])
						// Write contraction without spaces
						result.WriteByte('\'')
						result.WriteString(contraction)
						// Skip ahead
						i = contractionEnd
						text = text[i:]
						n = len(text)
						i = 0
						continue
					}
				}
			}
		}

		if text[i] == '\'' || text[i] == '"' {
			quoteChar := text[i]
			start := i
			i++

			// Find closing quote
			for i < n && text[i] != quoteChar {
				i++
			}

			if i < n && text[i] == quoteChar {
				content := text[start+1 : i]
				trimmed := strings.TrimSpace(content)

				if shouldPreserve(content) {
					result.WriteByte(quoteChar)
					result.WriteString(content)
					result.WriteByte(quoteChar)
				} else {
					result.WriteByte(quoteChar)
					result.WriteString(trimmed)
					result.WriteByte(quoteChar)
				}
				i++
			} else {
				// No closing quote found
				result.WriteString(text[start:i])
			}
		} else {
			result.WriteByte(text[i])
			i++
		}
	}

	return result.String()
}

func isSpaceOrPunctuation(c byte) bool {
	return c == ' ' || c == ',' || c == '.' || c == '!' || c == '?' || c == ';'
}

func shouldPreserve(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "":
		return true
	case len(s) == 1 && (s == "a" || s == "i"):
		return true
	case articles[s]:
		return true
	default:
		return false
	}
}
