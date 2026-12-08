// https://leetcode.com/problems/minimum-average-difference/
package main

func minimumAverageDifference(nums []int) int {
	pre := make([]int, len(nums)+1)
	for i := len(nums) - 1; i >= 0; i-- {
		pre[i] = pre[i+1] + nums[i]
	}
	res, curr := 0, pre[0]
	for i, post := 0, 0; i < len(nums); i++ {
		post += nums[i]
		diff := (post / (i + 1)) - (pre[i+1] / max(1, (len(nums)-1-i)))
		if diff < 0 {
			diff = -diff
		}
		if diff < curr {
			res, curr = i, diff
		}
	}
	return res
}

func main() {}
