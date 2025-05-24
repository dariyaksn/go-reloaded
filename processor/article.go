package processor

import (
	"strings"
)

func ProcessArticles(words []string) []string {
	var result []string
	i := 0

	for i < len(words) {
		if i < len(words)-1 {
			current := words[i]
			next := words[i+1]

			if (current == "a" || current == "A") && startsWithVowel(next) {
				if current == "a" {
					result = append(result, "an")
				} else {
					result = append(result, "An")
				}
				result = append(result, next) // Добавляем следующее слово!
				i += 2
				continue
			}
		}

		// Просто добавляем слово
		result = append(result, words[i])
		i++
	}

	return result
}

func startsWithVowel(word string) bool {
	if len(word) == 0 {
		return false
	}
	first := strings.ToLower(string(word[0]))
	return strings.ContainsAny(first, "aeiou")
}
