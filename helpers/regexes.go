package helpers

import "regexp"

var (
	// 7F(hex) или 7F (hex)
	HexPattern = regexp.MustCompile(`\b([0-9A-Fa-f]+)\s?\(hex\)|\b([01]+)\s?\(bin\)`)

	// 1010(bin) или 1010 (bin)
	BinPattern = regexp.MustCompile(`\b([01]+)\s*\(bin\)`)

	// hello (up) или hello (up,2)
	UpPattern = regexp.MustCompile(`([A-Za-z]+)\s*\((up)(?:,(\d+))?\)`)

	//  Hello (low) или Hello (low,2)
	LowPattern = regexp.MustCompile(`([A-Za-z]+)\s*\((low)(?:,(\d+))?\)`)

	//  hello (cap) или hello (cap,2)
	CapPattern = regexp.MustCompile(`([A-Za-z]+)\s*\((cap)(?:,(\d+))?\)`)

	// Одинарные кавычки: ' текст ' → 'текст'
	SingleQuotesPattern = regexp.MustCompile(`'\s*(.*?)\s*'`)

	// Двойные кавычки: " текст " → "текст"
	DoubleQuotesPattern = regexp.MustCompile(`"\s*(.*?)\s*"`)

	// "a" → "an" перед словами с гласной или h
	ArticlePattern = regexp.MustCompile(`\b(a|A)\s+([aeiouAEIOUhH])\w*`)

	// . . . → ...
	EllipsisPattern = regexp.MustCompile(`(\.\s*){2,}\.`)

	// Пробел перед знаками препинания → убрать
	PunctuationPattern = regexp.MustCompile(`\s*([.,!?;:])\s*`)

	// 2+ пробела → 1 пробел
	SpacesPattern = regexp.MustCompile(`\s+`)
)
