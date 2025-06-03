package processor

import (
	"regexp"
	"strings"
)

// 1
func FormatPunctuation(input string) string {
	re := regexp.MustCompile(`\s(?P<punct>[.,;:!?])`)
	input = re.ReplaceAllString(input, "$punct ")
	input = strings.Join(strings.Fields(input), " ")
	return strings.TrimSpace(input)
}
