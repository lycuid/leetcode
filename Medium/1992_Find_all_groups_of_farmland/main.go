// https://leetcode.com/problems/find-all-groups-of-farmland/
package main

func findFarmland(land [][]int) [][]int {
	res := make([][]int, 0, len(land)*len(land[0]))
	for i := range land {
		for j := 1; j < len(land[i]); j++ {
			if land[i][j] == 1 {
				land[i][j] = land[i][j-1] + 1
			}
		}
	}

	type tuple struct{ i, j int }
	cache := make(map[tuple]tuple)
	for j := range land[0] {
		var curr int
		for i := range land {
			if d := land[i][j]; d != 0 {
				curr++
				cache[tuple{i + 1 - curr, j + 1 - d}] = tuple{i, j}
			} else {
				curr = 0
			}
		}
	}
	for from, to := range cache {
		res = append(res, []int{from.i, from.j, to.i, to.j})
	}
	return res
}

func main() {}
