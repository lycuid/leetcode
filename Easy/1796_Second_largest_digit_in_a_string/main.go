// https://leetcode.com/problems/second-largest-digit-in-a-string/
package main

import "math/bits"

func secondHighest(s string) int {
	var mask uint16
	for _, ch := range s {
		if '0' <= ch && ch <= '9' {
			mask |= 1 << (ch - '0')
		}
	}
	if mask != 0 {
		mask &= ^(1 << (bits.Len16(mask) - 1))
	}
	return bits.Len16(mask) - 1
}

func main() {}
