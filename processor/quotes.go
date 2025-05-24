package processor

import (
	"regexp"
)

var quotesRegex = regexp.MustCompile(`«(.*?)»`)

func HandleQuotes(text string) string {
	return quotesRegex.ReplaceAllString(text, `"${1}"`)
}
