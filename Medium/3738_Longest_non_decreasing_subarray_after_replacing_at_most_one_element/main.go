// https://leetcode.com/problems/longest-non-decreasing-subarray-after-replacing-at-most-one-element/
package main

func solve(nums []int) (res int) {
	var prev, curr [2]int
	result := func() int {
		if nums[prev[1]] <= nums[min(curr[0]+1, curr[1])] {
			prev[1] = curr[1]
		} else {
			prev[1] = curr[0]
		}
		return prev[1] - prev[0] + 1
	}
	for i := range nums {
		if nums[i] < nums[curr[1]] {
			res = max(res, result())
			prev, curr[0] = curr, i
		}
		curr[1] = i
	}
	return max(res, result())
}

func longestSubarray(nums []int) int {
	res := solve(nums)
	for i, n := 0, len(nums)-1; i <= n/2; i++ {
		nums[i], nums[n-i] = -nums[n-i], -nums[i]
	}
	return max(res, solve(nums))
}

func main() {}
