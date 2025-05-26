package processor

import (
	"strings"
	"reloaded/helpers"
	"strconv"
)

func FixHex(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		words := strings.Split(line, " ")

		for j := 1; j < len(words); j++ {
			if words[j] == "(hex)" && helpers.HexPattern.MatchString(words[j-1]) {
				val, err := strconv.ParseInt(words[j-1], 16, 64)
				if err == nil {
					words[j-1] = strconv.FormatInt(val, 10)
					words = append(words[:j], words[j+1:]...) // удалить (hex)
					j--
				}
			}
		}

		lines[i] = strings.Join(words, " ")
	}

	return strings.Join(lines, "\n")
}
