// https://leetcode.com/problems/first-bad-version/
package main

func isBadVersion(version int) bool

func firstBadVersion(n int) (res int) {
	for res < n {
		if mid := res + (n-res)>>1; !isBadVersion(mid) {
			res = mid + 1
		} else {
			n = mid
		}
	}
	return res
}

func main() {}
