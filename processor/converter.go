package processor

import (
	"reloaded/helpers"
	"strconv"
	"strings"
)

func FixConvert(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		words := strings.Split(line, " ")
		j := 0
		for j < len(words) {
			word := words[j]
			if len(word) > 5 && (word[len(word)-5:] == "(hex)" || word[len(word)-5:] == "(bin)") {
				num := word[:len(word)-5]
				if helpers.HexTagPattern.MatchString("(hex)") && word[len(word)-5:] == "(hex)" {
					if helpers.HexPattern.MatchString(num) {
						if decimal, err := strconv.ParseInt(num, 16, 64); err == nil {
							words[j] = strconv.FormatInt(decimal, 10)
						}
					}
				} else if helpers.BinTagPattern.MatchString("(bin)") && word[len(word)-5:] == "(bin)" {
					if helpers.BinPattern.MatchString(num) {
						if decimal, err := strconv.ParseInt(num, 2, 64); err == nil {
							words[j] = strconv.FormatInt(decimal, 10)
						}
					}
				}
				j++
			} else if helpers.HexTagPattern.MatchString(word) && j > 0 {
				if helpers.HexPattern.MatchString(words[j-1]) {
					if decimal, err := strconv.ParseInt(words[j-1], 16, 64); err == nil {
						words[j-1] = strconv.FormatInt(decimal, 10)
					}
				}
				words = append(words[:j], words[j+1:]...)
				j--
			} else if helpers.BinTagPattern.MatchString(word) && j > 0 {
				if helpers.BinPattern.MatchString(words[j-1]) {
					if decimal, err := strconv.ParseInt(words[j-1], 2, 64); err == nil {
						words[j-1] = strconv.FormatInt(decimal, 10)
					}
				}
				words = append(words[:j], words[j+1:]...)
				j--
			} else {
				j++
			}
		}
		lines[i] = strings.Join(words, " ")
	}
	return strings.Join(lines, "\n")
}