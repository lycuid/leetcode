// https://leetcode.com/problems/first-matching-character-from-both-ends/
package main

func firstMatchingIndex(s string) int {
	for i, n := 0, len(s); i <= n/2; i++ {
		if s[i] == s[n-1-i] {
			return i
		}
	}
	return -1
}

func main() {}
