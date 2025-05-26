package processor

import (
	
	"reloaded/helpers"
	"strings"
)

func FixArticles(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		for {
			modifiedLine := helpers.ArticlePattern.ReplaceAllStringFunc(line, func(s string) string {
				parts := helpers.ArticlePattern.FindStringSubmatch(s)
				if parts == nil || len(parts) < 5 {
					return s
				}
				whitespace := parts[1]
				a := parts[2]
				quote := parts[3]
				rest := parts[4]

				if a == "A" {
					return whitespace + "An " + quote + rest
				} else {
					return whitespace + "an " + quote + rest
				}
			})
			if modifiedLine == line {
				break
			}
			line = modifiedLine
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}
