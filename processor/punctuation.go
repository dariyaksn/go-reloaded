package processor

import (
	"regexp"
	"reloaded/helpers"
	"strings"
)

func RemoveExtraSpaces(text string) string {
	return helpers.SpacesPattern.ReplaceAllString(strings.TrimSpace(text), " ")
}

func SpaceBeforePunctuation(text string) string {
	return helpers.PunctuationPattern.ReplaceAllString(text, "$1")
}

func SpaceAfterPunctuation(text string) string {
	re := regexp.MustCompile(`([.,!?;:])([^\s"'])`)
	return re.ReplaceAllString(text, "$1 $2")
}

func SpaceBeforeClose(text string) string {
	re := regexp.MustCompile(`\s+([)\]\}])`)
	return re.ReplaceAllString(text, "$1")
}
