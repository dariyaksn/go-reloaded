package processor

import (
	"regexp"
	"strings"
)

// 1
func FormatPunctuation(input string) string {
	var changed bool
	for {
		changed = false
		input = strings.TrimSpace(input)

		// Удаляем лишние пробелы перед знаками препинания
		re := regexp.MustCompile(`\s*([.,;:!?])`)
		newInput := re.ReplaceAllString(input, "$1")
		if newInput != input {
			input = newInput
			changed = true
		}

		// Удаляем лишние пробелы после знаков препинания
		// re = regexp.MustCompile(`([.,;:!?])\s*`)
		// newInput = re.ReplaceAllString(input, "$1 ")
		// if newInput != input {
		// 	input = newInput
		// 	changed = true
		// }

		if !changed {
			break
		}
	}
	return input
}
