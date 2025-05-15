package processor

import (
	"reloaded/helpers"
	"strconv"
)

func ProcessHex(input string) string {
	return helpers.HexPattern.ReplaceAllStringFunc(input, func(match string) string {
		submatches := helpers.HexPattern.FindStringSubmatch(match)
		if len(submatches) < 2 {
			return match
		}
		hexStr := submatches[1]
		dec, err := strconv.ParseInt(hexStr, 16, 64)
		if err != nil {
			return match
		}
		return helpers.HexPattern.ReplaceAllString(match, strconv.FormatInt(dec, 10))
	})
}

