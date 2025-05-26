package processor

import (
	"regexp"
	"strconv"
	"strings"
)

var casePattern = regexp.MustCompile(`([A-Za-z]+)\s*\((up|low|cap)(?:,(\d+))?\)`)

func ProcessCases(text string) string {
	return casePattern.ReplaceAllStringFunc(text, func(match string) string {
		matches := casePattern.FindStringSubmatch(match)
		// word := matches[1]
		mod := matches[2]
		countStr := matches[3]

		count := 1
		if countStr != "" {
			if c, err := strconv.Atoi(countStr); err == nil {
				count = c
			}
		}

		words := strings.Fields(text)
		index := -1
		for i, w := range words {
			if strings.Contains(w, match) {
				index = i
				break
			}
		}
		if index == -1 {
			return match
		}

		for i := 0; i < count && index+i < len(words); i++ {
			switch mod {
			case "up":
				words[index+i] = strings.ToUpper(words[index+i])
			case "low":
				words[index+i] = strings.ToLower(words[index+i])
			case "cap":
				words[index+i] = strings.Title(strings.ToLower(words[index+i]))
			}
		}

		return strings.Join(words, " ")
	})
}
