package processor

import (
	"fmt"
	"regexp"
	"strconv"
)

func ApplyHex(text string) string {
	re := regexp.MustCompile('(?i)([0-9a-f]{1,})(\)')
}