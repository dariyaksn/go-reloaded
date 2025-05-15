package proccessor

import (
	"reloaded/helpers"
	"strconv"
)

func ProcessBin(input string) string {
	return helpers.BinPattern.ReplaceAllStringFunc(input, func(match string) string {
		submatches := helpers.BinPattern.FindStringSubmatch(match)
		if len(submatches) < 2 {
			return match
		}
		binStr := submatches[1]
		dec, err := strconv.ParseInt(binStr, 2, 64)
		if err != nil {
			return match
		}
		return helpers.BinPattern.ReplaceAllString(match, strconv.FormatInt(dec, 10))
	})
}
