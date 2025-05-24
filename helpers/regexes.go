package helpers

import "regexp"

var (
	HexPattern              = regexp.MustCompile(`\b([0-9A-Fa-f]+)\s?\(hex\)|\b([01]+)\s?\(bin\)`)
	BinPattern              = regexp.MustCompile(`\b([01]+)\s*\(bin\)`)
	UpPattern               = regexp.MustCompile(`([A-Za-z]+)\s*\((up)(?:,(\d+))?\)`)
	LowPattern              = regexp.MustCompile(`([A-Za-z]+)\s*\((low)(?:,(\d+))?\)`)
	CapPattern              = regexp.MustCompile(`([A-Za-z]+)\s*\((cap)(?:,(\d+))?\)`)
	CasePattern             = regexp.MustCompile(`\(\s*(up|low|cap)\s*(?:,\s*(-?\d+))?\s*\)`)
	SingleQuotesPattern     = regexp.MustCompile(`'\s*(.*?)\s*'`)
	DoubleQuotesPattern     = regexp.MustCompile(`"\s*(.*?)\s*"`)
	ArticlePattern          = regexp.MustCompile(`\b(a|A)\s+([aeiouAEIOUhH])\w*`)
	EllipsisPattern         = regexp.MustCompile(`(\.\s*){2,}\.`)
	PunctuationPattern      = regexp.MustCompile(`\s*([.,!?;:])\s*`)
	SpacesPattern           = regexp.MustCompile(`\s+`)
	WordPattern             = regexp.MustCompile(`\b[\w']+\b`)
	SpaceBeforePunctPattern = regexp.MustCompile(`\s+([.,!?;:])`)
	MultipleSpacesPattern   = regexp.MustCompile(`\s+`)
)
