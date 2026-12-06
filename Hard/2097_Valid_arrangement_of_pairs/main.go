// https://leetcode.com/problems/valid-arrangement-of-pairs/
package main

func solve(node int, adj map[int][]int, res *[][]int) {
	for len(adj[node]) > 0 {
		child := adj[node][0]
		adj[node] = adj[node][1:]
		solve(child, adj, res)
		*res = append(*res, []int{node, child})
	}
}

func validArrangement(pairs [][]int) [][]int {
	var (
		res  = make([][]int, 0, len(pairs))
		adj  = make(map[int][]int, len(pairs))
		root = pairs[0][0]
	)

	degree := make(map[int]int)
	for _, p := range pairs {
		adj[p[0]] = append(adj[p[0]], p[1])
		degree[p[0]]++
		degree[p[1]]--
	}
	for node, deg := range degree {
		if deg == 1 {
			root = node
			break
		}
	}
	solve(root, adj, &res)
	for i, n := 0, len(res); i < n/2; i++ {
		res[i], res[n-1-i] = res[n-1-i], res[i]
	}
	return res
}

func main() {}
