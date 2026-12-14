// https://leetcode.com/problems/count-fertile-pyramids-in-a-land/
package main

func solve(grid [][]int) (res int) {
	var (
		prefix     = [2][]int{make([]int, len(grid[0])+1), make([]int, len(grid[0])+1)}
		cache      = [2][]int{make([]int, len(grid[0])), make([]int, len(grid[0]))}
		prev, curr = 0, 1
	)
	for i := range grid {
		prev, curr = curr, prev
		for j := range grid[i] {
			cache[curr][j], prefix[curr][j+1] = 0, 0
			if grid[i][j] == 1 {
				prefix[curr][j+1] = prefix[curr][j] + 1
				if d := prefix[prev][j]; d > 0 {
					cache[curr][j] = min((prefix[curr][j+1]-1)/2, cache[prev][j-1]+1)
				}
			}
			res += cache[curr][j]
		}
	}
	return res
}

func countPyramids(grid [][]int) int {
	res := solve(grid)
	for i, n := 0, len(grid); i < n/2; i++ {
		grid[i], grid[n-1-i] = grid[n-1-i], grid[i]
	}
	return res + solve(grid)
}

func main() {}
