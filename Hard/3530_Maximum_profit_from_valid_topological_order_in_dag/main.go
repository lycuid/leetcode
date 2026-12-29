// https://leetcode.com/problems/maximum-profit-from-valid-topological-order-in-dag/
package main

import "math/bits"

func maxProfit(n int, edges [][]int, score []int) (res int) {
	cache := make([]int, 1<<n)
	deps := make([]uint32, n)
	for i := 1; i < len(cache); i++ {
		cache[i] = -1
	}
	for _, e := range edges {
		deps[e[1]] |= 1 << e[0]
	}
	for i := range cache {
		dep := uint32(i)
		if cache[dep] == -1 {
			continue
		}
		mul := bits.OnesCount32(dep) + 1
		for j := 0; j < n; j++ {
			if dep&(1<<j) == 0 && dep&deps[j] == deps[j] {
				next := dep | (1 << j)
				cache[next] = max(cache[next], cache[dep]+score[j]*mul)
			}
		}
	}
	return cache[len(cache)-1]
}

func main() {}
