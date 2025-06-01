package processor

import "fmt"

func Process(text string) string {
	text = FormatPunctuation(text)
	fmt.Println(text)
	text = FixConvert(text)    // сначала числа (hex/bin)
	text = ProcessCases(text)  // потом up, low, cap
	text = ProcessQuotes(text) // потом кавычки
	// text = FormatPunctuation(text)  // потом знаки препинания и пробелы
	text = FixArticles(text) // потом артикли
	return text
}
