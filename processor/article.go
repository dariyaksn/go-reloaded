package processor

import (
	"regexp"
	"reloaded/helpers"
)

func FixArticles(text string) string {
	return helpers.ArticlePattern.ReplaceAllStringFunc(text, func(match string) string {
		re := regexp.MustCompile(`\b(a|A)\s+([aeiouAEIOUhH])`)
		return re.ReplaceAllString(match, "${1}n $2")
	})
}
