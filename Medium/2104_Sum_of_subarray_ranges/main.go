// https://leetcode.com/problems/sum-of-subarray-ranges/
package main

func subArrayRanges(nums []int) (res int64) {
	for i := range nums {
		val := [2]int{nums[i], nums[i]}
		for j := i; j >= 0; j-- {
			val[0], val[1] = min(val[0], nums[j]), max(val[1], nums[j])
			res += int64(val[1] - val[0])
		}
	}
	return res
}

func main() {}
