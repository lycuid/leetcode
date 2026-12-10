// https://leetcode.com/problems/replace-elements-in-an-array/
package main

func arrayChange(nums []int, operations [][]int) []int {
	index := make(map[int]int, len(nums))
	for i := range nums {
		index[nums[i]] = i
	}
	for _, op := range operations {
		nums[index[op[0]]], index[op[1]] = op[1], index[op[0]]
	}
	return nums
}

func main() {}
