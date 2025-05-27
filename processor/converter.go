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
		for j := 1; j < len(words); j++ {
			if helpers.HexTagPattern.MatchString(words[j]) {
				if helpers.HexPattern.MatchString(words[j-1]) {
					decimal, err := strconv.ParseInt(words[j-1], 16, 64)
					if err == nil {
						words[j-1] = strconv.FormatInt(decimal, 10)
					}
				}
				// В любом случае удаляем (hex)
				words = append(words[:j], words[j+1:]...)
				j--
			} else if helpers.BinTagPattern.MatchString(words[j]) {
				if helpers.BinPattern.MatchString(words[j-1]) {
					decimal, err := strconv.ParseInt(words[j-1], 2, 64)
					if err == nil {
						words[j-1] = strconv.FormatInt(decimal, 10)
					}
				}
				words = append(words[:j], words[j+1:]...)
				j--
			}
		}
		lines[i] = strings.Join(words, " ")
	}

	return strings.Join(lines, "\n")
}
