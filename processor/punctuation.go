package processor

import (
	"regexp"
	"strings"
)

func RemoveExtraSpaces(text string) string {
	re := regexp.MustCompile(`\s+`)
	return re.ReplaceAllString(strings.TrimSpace(text), " ")
}

func SpaceBeforePunctuation(text string) string {
	re := regexp.MustCompile(`\s+([.,!?;:])`)
	return re.ReplaceAllString(text, "$1")
}

func SpaceAfterPunctuation(text string) string {
	re := regexp.MustCompile(`([.,!?;:])([^\s"'])`)
	return re.ReplaceAllString(text, "$1 $2")
}

func SpaceBeforeClose(text string) string {
	re := regexp.MustCompile(`\s+([)\]\}])`)
	return re.ReplaceAllString(text, "$1")
}
