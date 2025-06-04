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
	re := regexp.MustCompile(`(?i)(.*?)\(\s*(up|low|cap)\s*,\s*(-?\d+)\s*\)`)
	simpleRe := regexp.MustCompile(`(?i)(.*?)\(\s*(up|low|cap)\s*\)`)

	for {
		changed := false

		// Обработка сложных команд с параметром
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			parts := re.FindStringSubmatch(match)
			if len(parts) < 4 {
				return match
			}

			prefix := parts[1]
			cmd := strings.ToLower(parts[2])
			numStr := parts[3]

			n, err := strconv.Atoi(numStr)
			if err != nil {
				return match
			}

			words := strings.Fields(prefix)
			if len(words) == 0 {
				return match
			}

			var indexes []int
			if n >= 0 {
				start := len(words) - n
				if start < 0 {
					start = 0
				}
				for i := start; i < len(words); i++ {
					indexes = append(indexes, i)
				}
			} else {
				index := len(words) + n
				if index < 0 {
					index = 0
				}
				indexes = append(indexes, index)
			}

			for _, i := range indexes {
				if i >= 0 && i < len(words) {
					switch cmd {
					case "up":
						words[i] = toUp(strings.TrimSpace(words[i]))
					case "low":
						words[i] = toLow(strings.TrimSpace(words[i]))
					case "cap":
						words[i] = cap(strings.TrimSpace(words[i]))
					}
				}
			}

			changed = true
			return strings.Join(words, " ")
		})

		// Обработка простых команд без числа
		text = simpleRe.ReplaceAllStringFunc(text, func(match string) string {
			parts := simpleRe.FindStringSubmatch(match)
			if len(parts) < 3 {
				return match
			}

			prefix := parts[1]
			cmd := strings.ToLower(parts[2])

			words := strings.Fields(prefix)
			if len(words) == 0 {
				return match
			}

			last := len(words) - 1
			switch cmd {
			case "up":
				words[last] = toUp(words[last])
			case "low":
				words[last] = toLow(words[last])
			case "cap":
				words[last] = cap(words[last])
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
