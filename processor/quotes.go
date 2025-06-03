package processor

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func Quotes(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		apandpunc := true
		for _, ch := range line {
			if ch != '\'' && !strings.ContainsRune(".,!?:;", ch) {
				apandpunc = false
				break
			}
		}

		if apandpunc && len(line) > 0 {
			var processed []rune
			count := 0
			for j := 0; j < len(line); j++ {
				if line[j] == '\'' {
					count++
					processed = append(processed, '\'')
					if count == 2 {
						if j+1 < len(line) && line[j+1] == '\'' {
							processed = append(processed, ' ')
						}
						count = 0
					}
				} else {
					count = 0
					processed = append(processed, rune(line[j]))
				}
			}
			line = string(processed)
			line = regexp.MustCompile(`\s+([.,!?:;])`).ReplaceAllString(line, "$1")
			line = regexp.MustCompile(`([.,!?:;])([^.,!?:;'\\s])`).ReplaceAllString(line, "$1 $2")
			lines[i] = line
			continue
		}

		change := fmt.Sprintf("__APOSTROPHE_%d_", time.Now().UnixNano())
		line = regexp.MustCompile(`\b(\w+)'(\w+)\b`).ReplaceAllStringFunc(line, func(match string) string {
			return strings.ReplaceAll(match, "'", change)
		})

		var newline strings.Builder
		count := 0
		for j := 0; j < len(line); j++ {
			if line[j] == '\'' {
				count++
				newline.WriteByte('\'')
				if count == 2 {
					if j+1 < len(line) && line[j+1] == '\'' {
						newline.WriteByte(' ')
					}
					count = 0
				}
			} else {
				count = 0
				newline.WriteByte(line[j])
			}
		}
		line = newline.String()

		// Новая логика обработки кавычек
		reQuotes := regexp.MustCompile(`'\s*([^']+?)\s*'`)
		countRepl := 0
		line = reQuotes.ReplaceAllStringFunc(line, func(match string) string {
			countRepl++
			submatches := reQuotes.FindStringSubmatch(match)
			content := ""
			if len(submatches) == 2 {
				content = submatches[1]
			} else {
				content = match
			}
			return "'" + content + "'"
		})

		line = strings.ReplaceAll(line, change, "'")
		lines[i] = line
	}

	return strings.Join(lines, "\n")
}
