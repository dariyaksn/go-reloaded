package processor

import (
	"regexp"
	"strings"
)

func FormatPunctuation(input string) string {
	input = strings.TrimSpace(input)

	// Удаляем пробелы перед знаками препинания
	re := regexp.MustCompile(`\s+([.,;:!?])`)
	input = re.ReplaceAllString(input, "$1")

	// Ставим ровно один пробел после , . ; : если его нет
	re = regexp.MustCompile(`([.,;:])([^\s])`)
	input = re.ReplaceAllString(input, "$1 $2")

	// Убираем пробелы перед !!, ?? и другими многократными знаками
	re = regexp.MustCompile(`\s+(!+|\?+)`)
	input = re.ReplaceAllString(input, "$1")

	return input
}
