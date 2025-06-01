package processor

import (
	"reloaded/helpers"
	"strconv"
	"strings"
)

func ProcessCases(text string) string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = processLine(lines[i])
	}
	return strings.Join(lines, "\n")
}

func processLine(line string) string {
	for {
		lastOpen := strings.LastIndex(line, "(")
		if lastOpen == -1 {
			break
		}

		closePos := findClosingBracket(line[lastOpen:])
		if closePos == -1 {
			break
		}
		closePos += lastOpen

		if closePos >= len(line) {
			break
		}

		fullMatch := line[lastOpen : closePos+1]
		submatches := helpers.CasePattern.FindStringSubmatch(fullMatch)
		if len(submatches) == 0 {
			line = line[:lastOpen] + line[closePos+1:]
			continue
		}

		mod := strings.ToLower(submatches[1])
		count := 1
		if len(submatches) > 2 && submatches[2] != "" {
			if c, err := strconv.Atoi(submatches[2]); err == nil {
				count = c
			}
		}

		contentStart := lastOpen + len(submatches[0])
		if contentStart > closePos {
			contentStart = closePos
		}

		content := line[contentStart:closePos]
		processedContent := processLine(content)

		before := line[:lastOpen]
		words := strings.Fields(before)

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
				if len(words[j]) > 0 {
					words[j] = strings.ToUpper(words[j][:1]) + strings.ToLower(words[j][1:])
				}
			}
		}

		newBefore := strings.Join(words, " ")
		after := line[closePos+1:]

		// Если после команды идёт пунктуация — не ставим пробел
		needsSpace := true
		if len(after) > 0 {
			firstChar := after[0]
			if strings.ContainsRune(":.,;!?)]", rune(firstChar)) {
				needsSpace = false
			}
		}

		if needsSpace {
			line = newBefore + " " + processedContent + after
		} else {
			line = newBefore + processedContent + after
		}
	}
	return strings.TrimSpace(line)
}

func findClosingBracket(s string) int {
	level := 0
	for i, c := range s {
		if c == '(' {
			level++
		} else if c == ')' {
			level--
			if level == 0 {
				return i
			}
		}
	}
	return -1
}
