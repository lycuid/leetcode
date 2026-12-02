// https://leetcode.com/problems/smallest-string-with-swaps/
package main

import "sort"

func smallestStringWithSwaps(s string, pairs [][]int) string {
	parent := make([]int, len(s))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if x != parent[x] {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	for _, p := range pairs {
		if px, py := find(p[0]), find(p[1]); px != py {
			parent[py] = px
		}
	}
	groups := make(map[int][]int)
	for i := 0; i < len(s); i++ {
		root := find(i)
		groups[root] = append(groups[root], i)
	}

	res := []byte(s)
	tmp := make([]int, 0, len(s))
	for i := 0; i < len(s); i++ {
		group, found := groups[i]
		if !found {
			continue
		}
		tmp = append(tmp[:0], group...)
		sort.Slice(tmp, func(i, j int) bool {
			return s[tmp[i]] < s[tmp[j]]
		})
		for j := 0; j < len(group); j++ {
			res[group[j]] = s[tmp[j]]
		}
	}
	return string(res)
}

func main() {}
