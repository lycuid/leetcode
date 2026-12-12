// https://leetcode.com/problems/maximum-product-of-three-elements-after-one-replacement/
package main

func maxProduct(nums []int) int64 {
	cache := [2]int{0, 1}
	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}
	if abs(nums[cache[0]]) < abs(nums[cache[1]]) {
		cache[0], cache[1] = cache[1], cache[0]
	}
	for i := 2; i < len(nums); i++ {
		if abs(nums[i]) > abs(nums[cache[1]]) {
			cache[1] = i
		}
		if abs(nums[cache[1]]) > abs(nums[cache[0]]) {
			cache[0], cache[1] = cache[1], cache[0]
		}
	}
	return int64(abs(nums[cache[0]])) * int64(abs(nums[cache[1]])) * 1e5
}

func main() {}
