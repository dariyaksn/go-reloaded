package processor

import "fmt"

func Process(text string) string {
	text = FormatPunctuation(text)
	// fmt.Println(text)
	text = FixConvert(text)
	text = Case(text)
	text = FormatPunctuation(text)
	text = Quotes(text)
	fmt.Println(text)
	// text = FormatPunctuation(text)  // потом знаки препинания и пробелы
	text = FixArticles(text) // потом артикли

	return text
}
