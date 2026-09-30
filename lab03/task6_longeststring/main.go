package main

import (
	"fmt"
	"unicode/utf8"
)

func findLongest(strs []string) string {
	maxLen := 0
	longestStr := ""

	for i := 0; i < len(strs); i++ {
		if len(strs[i]) > maxLen {
			maxLen = len(strs[i])
			longestStr = strs[i]
		}
	}

	return longestStr
}

func findLongestByRunes(strs []string) string {
	maxLen := 0
	longestStr := ""

	for _, s := range strs {
		runeCount := utf8.RuneCountInString(s)

		if runeCount > maxLen {
			maxLen = runeCount
			longestStr = s
		}
	}

	return longestStr
}

func main() {
	words := []string{"кот", "путешествие", "код", "алгоритм", "го", "international"}
	words_utf8 := []string{"cat", "кот", "international", "огромнооооое"}

	fmt.Println("Самая длинная строка:", findLongest(words))
	fmt.Println("Самая длинная строка UTF-8:", findLongestByRunes(words_utf8))
}
