package processor

import (
	"reloaded/helpers"
	"strconv"
	"strings"
	"unicode"
)

func ProcessCases(text string) string {
	re := helpers.CasePattern // В твоём helpers сделай такую переменную

	for re.MatchString(text) {
		matches := re.FindAllStringSubmatchIndex(text, -1)
		if len(matches) == 0 {
			break
		}

		match := matches[len(matches)-1]

		cmd := text[match[2]:match[3]]
		countStr := ""
		if match[4] != -1 && match[5] != -1 {
			countStr = text[match[4]:match[5]]
		}

		count := 1
		if countStr != "" {
			if n, err := strconv.Atoi(countStr); err == nil {
				count = n
			}
		}

		before := text[:match[0]]
		after := text[match[1]:]

		wordRe := helpers.WordPattern

		if count < 0 {
			count = -count
			wordMatches := wordRe.FindAllStringIndex(after, -1)
			if len(wordMatches) < count {
				count = len(wordMatches)
			}
			runes := []rune(after)
			for i := 0; i < count; i++ {
				start, end := wordMatches[i][0], wordMatches[i][1]
				word := string(runes[start:end])
				switch cmd {
				case "up":
					word = strings.ToUpper(word)
				case "low":
					word = strings.ToLower(word)
				case "cap":
					word = capitalizeWord(word)
				}
				for j, r := range word {
					runes[start+j] = r
				}
			}
			after = string(runes)
		} else {
			wordMatches := wordRe.FindAllStringIndex(before, -1)
			if len(wordMatches) < count {
				count = len(wordMatches)
			}
			runes := []rune(before)
			for i := 0; i < count; i++ {
				start, end := wordMatches[len(wordMatches)-1-i][0], wordMatches[len(wordMatches)-1-i][1]
				word := string(runes[start:end])
				switch cmd {
				case "up":
					word = strings.ToUpper(word)
				case "low":
					word = strings.ToLower(word)
				case "cap":
					word = capitalizeWord(word)
				}
				for j, r := range word {
					runes[start+j] = r
				}
			}
			before = string(runes)
		}

		text = before + after
	}

	text = helpers.SpaceBeforePunctPattern.ReplaceAllString(text, "$1")
	text = helpers.MultipleSpacesPattern.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)

	return text
}

func capitalizeWord(word string) string {
	if len(word) == 0 {
		return word
	}
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}
