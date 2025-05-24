package processor

import (
	"reloaded/helpers"
	"strings"
	"unicode"
)

func ProcessCases(words []string) []string {
	var result []string

	for _, word := range words {
		if match := helpers.UpPattern.FindStringSubmatch(word); match != nil {
			result = append(result, strings.ToUpper(word))
			continue
		}

		if match := helpers.LowPattern.FindStringSubmatch(word); match != nil {
			result = append(result, strings.ToLower(word))
			continue
		}

		if match := helpers.CapPattern.FindStringSubmatch(word); match != nil {
			result = append(result, capitalize(word))
			continue
		}

		// Если ни один паттерн не подошёл — добавляем слово без изменений
		result = append(result, word)
	}

	return result
}

func capitalize(word string) string {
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

