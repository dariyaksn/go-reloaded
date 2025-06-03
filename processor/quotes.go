package processor

import (
	"regexp"
	"strings"
	"unicode"
)

var contractions = map[string]bool{
	"'t":  true,
	"'ll": true,
	"'ve": true,
	"'m":  true,
	"'s":  true,
	"'re": true,
	"'d":  true,
}

func formatQuotes(text string) string {
	processEmptyQuotes := func(text string) string {
		reEmptyDouble := regexp.MustCompile(`"{2,}`)
		text = reEmptyDouble.ReplaceAllStringFunc(text, func(match string) string {
			pairs := len(match) / 2
			result := make([]string, pairs)
			for i := 0; i < pairs; i++ {
				result[i] = `""`
			}
			return strings.Join(result, " ")
		})

		reEmptySingle := regexp.MustCompile(`'{2,}`)
		text = reEmptySingle.ReplaceAllStringFunc(text, func(match string) string {
			pairs := len(match) / 2
			result := make([]string, pairs)
			for i := 0; i < pairs; i++ {
				result[i] = "''"
			}
			return strings.Join(result, " ")
		})
		return text
	}

	isPunctuation := func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSpace(r)
	}

	isContraction := func(text string, pos int) bool {
		for contraction := range contractions {
			if pos+len(contraction) <= len(text) && text[pos:pos+len(contraction)] == contraction {
				return true
			}
		}
		return false
	}

	processContractions := func(content string) string {
		for contraction := range contractions {
			content = strings.ReplaceAll(content, "' "+contraction[1:], contraction)
		}
		return content
	}

	processDoubleQuotes := func(text string) string {
		reDouble := regexp.MustCompile(`"([^"]*)"`)
		return reDouble.ReplaceAllStringFunc(text, func(match string) string {
			if match == `""` {
				return match
			}
			content := match[1 : len(match)-1]
			content = strings.TrimSpace(content)
			content = processContractions(content)

			pos := strings.Index(text, match) + len(match)
			if pos < len(text) && !isPunctuation(rune(text[pos])) {
				return `"` + content + `" `
			}
			return `"` + content + `"`
		})
	}

	processSingleQuotes := func(text string) string {
		reSingle := regexp.MustCompile(`'([^']*)'`)
		return reSingle.ReplaceAllStringFunc(text, func(match string) string {
			if match == "''" {
				return match
			}
			content := match[1 : len(match)-1]
			content = strings.TrimSpace(content)
			content = processContractions(content)

			pos := strings.Index(text, match) + len(match)

			if pos < len(text) && isContraction(text, pos-1) {
				return "'" + content + "'"
			}

			if pos < len(text) && !isPunctuation(rune(text[pos])) {
				return "'" + content + "' "
			}
			return "'" + content + "'"
		})
	}

	ProcessPunctuation := func(text string) string {
		rePunctuation := regexp.MustCompile(`[""''][,.:;!?]\s*`)
		return rePunctuation.ReplaceAllStringFunc(text, func(match string) string {
			return match[:2] + " "
		})
	}

	text = processEmptyQuotes(text)
	text = processDoubleQuotes(text)
	text = processSingleQuotes(text)
	text = ProcessPunctuation(text)
	return text
}
