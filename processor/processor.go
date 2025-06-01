package processor

func Process(text string) string {
	text = ProcessQuotes(text)
	text = FormatPunctuation(text)
	text = FixConvert(text)
	text = ProcessCases(text)
	text = FixArticles(text)
	return text
}
