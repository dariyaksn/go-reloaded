package processor

import (
	"regexp"
	"strconv"
	"strings"
)

func toUp(str string) string {
	return strings.ToUpper(str) + " "
}

func toLow(str string) string {
	return strings.ToLower(str) + " "
}

func cap(str string) string {
	if len(str) == 0 {
		return str
	}
	first := string(str[0])
	rest := ""
	if len(str) > 1 {
		rest = strings.ToLower(str[1:])
	}
	switch first {
	case "'", "\"", "(":
		if len(str) > 1 {
			return first + strings.ToUpper(string(str[1])) + rest[1:] + " "
		}
		return first
	default:
		return strings.ToUpper(first) + rest + " "
	}
}

func Case(text string) string {
	re := regexp.MustCompile(`(?i)(.*?)\(\s*(up|low|cap)\s*(?:,\s*(\d+)\s*)?\)`)

	for {
		changed := false
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			parts := re.FindStringSubmatch(match)
			if len(parts) < 4 {
				return match
			}

			prefix := parts[1]
			cmd := strings.ToLower(parts[2])
			numStr := parts[3]

			words := strings.Fields(prefix)
			if len(words) == 0 {
				return match
			}

			// Apply the transformation
			if numStr == "" {
				// Single word transformation
				last := len(words) - 1
				switch cmd {
				case "up":
					words[last] = toUp(words[last])
				case "low":
					words[last] = toLow(words[last])
				case "cap":
					words[last] = cap(words[last])
				}
			} else {
				// Multiple words transformation
				n, err := strconv.Atoi(numStr)
				if err != nil || n > len(words) {
					n = len(words)
				}
				start := len(words) - n
				if start < 0 {
					start = 0
				}
				for i := start; i < len(words); i++ {
					switch cmd {
					case "up":
						words[i] = toUp(words[i])
					case "low":
						words[i] = toLow(words[i])
					case "cap":
						words[i] = cap(words[i])
					}
				}
			}

			changed = true
			return strings.Join(words, " ")
		})

		if !changed {
			break
		}
	}
	return text
}
