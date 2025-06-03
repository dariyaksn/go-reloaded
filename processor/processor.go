package processor

import "fmt"

func Process(text string) string {
	text = FormatPunctuation(text)
	// fmt.Println(text)
	text = FixConvert(text)
	text = ProcessCases(text)
	text = ProcessQuotes(text)
	// text = SingleQuotes(text)
	// text = removeUnpairedSingleQuotes(text)
	fmt.Println(text)
	// text = FormatPunctuation(text)  // потом знаки препинания и пробелы
	text = FixArticles(text) // потом артикли

	return text
}
