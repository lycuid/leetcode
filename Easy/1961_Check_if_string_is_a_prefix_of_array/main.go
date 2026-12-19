// https://leetcode.com/problems/check-if-string-is-a-prefix-of-array/
package main

func isPrefixString(s string, words []string) bool {
	for _, word := range words {
		if len(s) < len(word) || s[:len(word)] != word {
			break
		}
		s = s[len(word):]
	}
	return len(s) == 0
}

func main() {}
