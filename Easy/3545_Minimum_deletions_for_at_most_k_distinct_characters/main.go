// https://leetcode.com/problems/minimum-deletions-for-at-most-k-distinct-characters/
package main

import "sort"

func minDeletion(s string, k int) (res int) {
	var freq [26]int
	for _, ch := range s {
		freq[ch-'a']++
	}
	sort.Ints(freq[:])
	for i := range freq[:len(freq)-k] {
		res += freq[i]
	}
	return res
}

func main() {}
