package helpers

import "regexp"

var (
	HexPattern              = regexp.MustCompile(`^[0-9A-Fa-f]+$`)
	HexTagPattern           = regexp.MustCompile(`^\(hex\)$`)
	BinPattern              = regexp.MustCompile(`^[01]+$`)
	BinTagPattern           = regexp.MustCompile(`^\(bin\)$`)
	CasePattern             = regexp.MustCompile(`(?i)\((up|low|cap)(?:\s*,\s*(\d+))?\)`)
	SingleQuotesPattern     = regexp.MustCompile(`'\s*(.*?)\s*'`)
	DoubleQuotesPattern     = regexp.MustCompile(`"\s*(.*?)\s*"`)
	ArticlePattern          = regexp.MustCompile(`(?i)(\s|^|[^a-z0-9])\b(a|an)\b\s*('{0,1}|"{0,1})(\w+)`)
	EllipsisPattern         = regexp.MustCompile(`(\.\s*){2,}\.`)
	PunctuationPattern      = regexp.MustCompile(`\s*([.,!?;:])\s*`)
	SpacesPattern           = regexp.MustCompile(`\s+`)
	WordPattern             = regexp.MustCompile(`\b[\w']+\b`)
	SpaceBeforePunctPattern = regexp.MustCompile(`\s+([.,!?;:])`)
	MultipleSpacesPattern   = regexp.MustCompile(`\s+`)
)
