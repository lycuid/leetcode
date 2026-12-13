// https://leetcode.com/problems/replace-all-digits-with-characters/
package main

func replaceDigits(s string) string {
	chars := make([]byte, len(s))
	for i := range s {
		if ch := s[i]; i%2 == 0 {
			chars[i] = ch
		} else {
			chars[i] = chars[i-1] + byte(ch-'0')
		}
	}
	return string(chars)
}

func main() {}
