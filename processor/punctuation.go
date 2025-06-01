package processor

import (
	"reloaded/helpers"
	"strings"
)

// 1
func FormatPunctuation(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			line = helpers.RemoveSpaceBetweenWords.ReplaceAllString(line, " ")
			line = helpers.RemoveSpace.ReplaceAllString(line, "$1$2")
			line = helpers.AddSpace.ReplaceAllString(line, "$1 $2")
			line = strings.TrimSpace(line)
			lines[i] = line
		}
	}
	return strings.Join(lines, "\n")
}
