package stringutils

import "strings"

func Reverse(s string) string {
	runes := []rune(s)
	var b strings.Builder

	for i := len(runes) - 1; i >= 0; i-- {
		b.WriteRune(runes[i])
	}

	return b.String()
}
