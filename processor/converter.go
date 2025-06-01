package processor

import (
	"reloaded/helpers"
	"strconv"
)

func FixConvert(text string) string {
	converted := true
	for converted {
		converted = false

		// bin: 101001 (bin)
		text = helpers.BinTagPattern.ReplaceAllStringFunc(text, func(match string) string {
			sub := helpers.BinTagPattern.FindStringSubmatch(match)
			if len(sub) < 2 {
				return match
			}
			if val, err := strconv.ParseInt(sub[1], 2, 64); err == nil {
				converted = true
				return strconv.FormatInt(val, 10)
			}
			return match
		})

		// hex: ffffff (hex)
		text = helpers.HexTagPattern.ReplaceAllStringFunc(text, func(match string) string {
			sub := helpers.HexTagPattern.FindStringSubmatch(match)
			if len(sub) < 2 {
				return match
			}
			if val, err := strconv.ParseInt(sub[1], 16, 64); err == nil {
				converted = true
				return strconv.FormatInt(val, 10)
			}
			return match
		})

		// Убираем оставшиеся теги (bin) / (hex), если стояли отдельно
		text = helpers.StandaloneBinPattern.ReplaceAllString(text, "")
		text = helpers.StandaloneHexPattern.ReplaceAllString(text, "")
	}
	return text
}
