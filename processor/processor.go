package processor

func Process(text string) string {
	text = HandleQuotes(text)
	text = RemoveExtraSpaces(text)
	text = SpaceBeforePunctuation(text)
	text = SpaceAfterPunctuation(text)
	text = SpaceBeforeClose(text)
	text = ProcessHex(text)
	text = ProcessHex(text)
	text = ProcessBin(text)
	text = capitalize(text)
	return text
}
