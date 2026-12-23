// https://leetcode.com/problems/total-appeal-of-a-string/
package main

func appealSum(s string) (res int64) {
	var (
		index [26]int
		sum   int
	)
	for i := range index {
		index[i] = -1
	}
	for i := range s {
		ch := s[i] - 'a'
		sum, index[ch] = sum+i-index[ch], i
		res += int64(sum)
	}
	return res
}

func main() {}
