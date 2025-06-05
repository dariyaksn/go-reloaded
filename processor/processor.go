package processor

import (
	"fmt"
	"regexp"
)

func fixDoubleWhitespaces(text string) string {
	re := regexp.MustCompile(`\s{2,}`)
	return re.ReplaceAllString(text, " ")
}

func Process(text string) string {
	text = FormatPunctuation(text)
		text = fixDoubleWhitespaces(text)
	// fmt.Println(text)
	text = FixConvert(text)
	text = Case(text)
	text = FormatPunctuation(text)
	text = Quotes(text)
	fmt.Println(text)
    // text = FormatPunctuation(text)  // потом знаки препинания и пробелы
	text = FixArticles(text)          // потом артикли
	text = fixDoubleWhitespaces(text) // убираем двойные пробелы

	return text
}
