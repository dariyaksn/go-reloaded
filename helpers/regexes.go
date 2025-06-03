package helpers

import "regexp"

var (
	BinTagPattern = regexp.MustCompile(`(?i)([01]+)\s*\(\s*bin\s*\)`)
	HexTagPattern = regexp.MustCompile(`(?i)([0-9a-fA-F]+)\s*\(\s*hex\s*\)`)
	// для отдельных стоящих тегов
	StandaloneBinPattern = regexp.MustCompile(`(?i)\(\s*bin\s*\)`)
	StandaloneHexPattern = regexp.MustCompile(`(?i)\(\s*hex\s*\)`)
	// CasePattern          = regexp.MustCompile(`(?i)\([ ]*(up|low|cap)(?:\s*,\s*(\d+))?[ ]*\)`)
	ArticlePattern = regexp.MustCompile(`(?i)(\s|^|[^a-z0-9])\b(a|an)\b\s*('{0,1}\s*|"{0,1})(\w+)`)
	// SingleQuotes            = regexp.MustCompile(`/\s*'\s*(.*?)\s*'\s*/gm`)
	RemoveSpaceBetweenWords = regexp.MustCompile(`[ \t]+`)
	RemoveSpace             = regexp.MustCompile(`(\S)\s+([.,!?:;])`)
	AddSpace                = regexp.MustCompile(`([.,!?:;])([^\s.,!?:;'"])`)
)
