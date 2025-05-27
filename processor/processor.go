package processor

func Process(text string) string {
	text = HandleQuotes(text)
	text = RemoveExtraSpaces(text)
	text = SpaceBeforePunctuation(text)
	text = SpaceAfterPunctuation(text)
	text = SpaceBeforeClose(text)
	text = FixConvert(text)
	text = ProcessCases(text)
	text = FixArticles(text)
	return text
}
