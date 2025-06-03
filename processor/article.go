package processor

import (
	"fmt"
	"reloaded/helpers"
	"strings"
)

var anExceptions = map[string]bool{
	"honored": true,
	"honest":  true,
	"hour":    true,
	"honor":   true,
	"heir":    true,
	"for":     true,
	"nor":     true,
	"but":     true,
	"so":      true,
}

var aExceptions = map[string]bool{
	"user":     true,
	"unicorn":  true,
	"universe": true,
	"unit":     true,
	"europe":   true,
	"euro":     true,
	"eurasian": true,
	"utensil":  true,
	"ufo":      true,
	"and":      true,
	"or":       true,
	"yet":      true,
	"a":        true,
	"i":        true,
	"u":        true,
	"e":        true,
	"o":        true,
}

func FixArticles(text string) string {
	return helpers.ArticlePattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := helpers.ArticlePattern.FindStringSubmatch(match)
		if len(parts) < 5 {
			return match
		}

		space := parts[1]
		article := parts[2]
		quote := parts[3]
		word := parts[4]
		fmt.Printf("Проверка space: %#v\n", parts)

		wordLower := strings.ToLower(word)
		first := wordLower[0]

		correctArticle := "a"

		if anExceptions[wordLower] {
			correctArticle = "an"
		} else if aExceptions[wordLower] {
			correctArticle = "a"
		} else if isVowel(first) {
			correctArticle = "an"
		} else if first == 'h' {
			correctArticle = "a"
		}

		if isUpper(article[0]) {
			correctArticle = strings.Title(correctArticle)
		}

		// Здесь пробел между article и word идет после quote
		return space + correctArticle + " " + quote + word
	})
}

func isVowel(ch byte) bool {
	return strings.ContainsRune("aeiou", rune(ch))
}

func isUpper(ch byte) bool {
	return ch >= 'A' && ch <= 'Z'
}
