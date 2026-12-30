// https://leetcode.com/problems/kth-distinct-string-in-an-array/
package main

func kthDistinct(arr []string, k int) string {
	freq := make(map[string]int)
	for _, word := range arr {
		freq[word]++
	}
	for _, word := range arr {
		if freq[word] == 1 {
			if k--; k == 0 {
				return word
			}
		}
	}
	return ""
}

func main() {}
