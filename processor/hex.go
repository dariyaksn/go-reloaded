package processor

import (
	"reloaded/helpers"
	"strings"
)

func FixHex(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		words := strings.Split(line, " ")

		for j := 1; j < len(words); j++ {
			if helpers.HexPattern.MatchString(words[j]) {
				words[j-1] = FixHex(words[j-1]) // теперь вызываем локально
				words = append(words[:j], words[j+1:]...)
				j--
			}
		}

		lines[i] = strings.Join(words, " ")
	}

	return strings.Join(lines, "\n")
}
