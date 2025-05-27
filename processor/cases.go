package processor

import (
	"reloaded/helpers"
	"strconv"
	"strings"
)

func ProcessCases(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		for {
			loc := helpers.CasePattern.FindStringIndex(line)
			if loc == nil {
				break
			}

			match := line[loc[0]:loc[1]]
			submatches := helpers.CasePattern.FindStringSubmatch(match)
			mod := strings.ToLower(submatches[1])
			countStr := submatches[2]

			count := 1
			if countStr != "" {
				if c, err := strconv.Atoi(countStr); err == nil {
					count = c
				}
			}

			before := line[:loc[0]]
			after := line[loc[1]:]
			words := strings.Fields(before)

			if len(words) == 0 {
				line = before + after
				continue
			}

			start := len(words) - count
			if start < 0 {
				start = 0
			}

			for j := start; j < len(words); j++ {
				switch mod {
				case "up":
					words[j] = strings.ToUpper(words[j])
				case "low":
					words[j] = strings.ToLower(words[j])
				case "cap":
					words[j] = capitalize(words[j])
				}
			}

			newBefore := strings.Join(words, " ")
			line = newBefore + after
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func capitalize(word string) string {
	if len(word) == 0 {
		return ""
	}
	return strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
}
