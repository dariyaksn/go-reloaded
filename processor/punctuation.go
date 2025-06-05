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

	// Преобразуем . . . или . .. или ... в ...
	re = regexp.MustCompile(`(\. ?){3,}`)
	input = re.ReplaceAllString(input, "...")

	// Добавляем пробел после , . ; : если после них идёт буква или цифра
	re = regexp.MustCompile(`([.,;:])([^\s.,;:!?])`)
	input = re.ReplaceAllString(input, "$1 $2")

	return input
}
