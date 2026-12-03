// https://leetcode.com/problems/sort-items-by-groups-respecting-dependencies/
package main

type LessFn func(int, int) bool

type PriorityQueue struct {
	items []int
	less  LessFn
}

func makePQ(less LessFn) PriorityQueue {
	return PriorityQueue{make([]int, 1), less}
}

func (pq PriorityQueue) empty() bool { return len(pq.items) == 1 }

func (pq *PriorityQueue) push(item int) {
	pq.items = append(pq.items, item)
	for i := len(pq.items) - 1; i > 1 && pq.less(pq.items[i], pq.items[i/2]); i /= 2 {
		pq.items[i], pq.items[i/2] = pq.items[i/2], pq.items[i]
	}
}

func (pq *PriorityQueue) pop() int {
	item, n := pq.items[1], len(pq.items)-1
	pq.items[1], pq.items = pq.items[n], pq.items[:n]
	for i, j := 1, 2; j < n; i, j = j, j*2 {
		if j+1 < n && pq.less(pq.items[j+1], pq.items[j]) {
			j++
		}
		if pq.less(pq.items[i], pq.items[j]) {
			break
		}
		pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
	}
	return item
}

type Graph struct {
	adj      map[int]map[int]struct{}
	indegree []int
}

func makeGraph(n int, nodes [][]int, resolve func(int) int) (graph Graph) {
	graph.adj = make(map[int]map[int]struct{})
	graph.indegree = make([]int, n)
	for child_node, parents := range nodes {
		child := resolve(child_node)
		for _, parent_node := range parents {
			parent := resolve(parent_node)
			if parent == child {
				continue
			}
			if _, found := graph.adj[parent]; !found {
				graph.adj[parent] = make(map[int]struct{})
			}
			if _, found := graph.adj[parent][child]; !found {
				graph.adj[parent][child] = struct{}{}
				graph.indegree[child]++
			}
		}
	}
	return graph
}

func (graph *Graph) topsort(less LessFn) []int {
	res := make([]int, 0, len(graph.indegree))
	pq := makePQ(less)
	for node, deg := range graph.indegree {
		if deg == 0 {
			pq.push(node)
		}
	}
	for !pq.empty() {
		node := pq.pop()
		res = append(res, node)
		for child := range graph.adj[node] {
			if graph.indegree[child]--; graph.indegree[child] == 0 {
				pq.push(child)
			}
		}
	}
	if len(res) != len(graph.indegree) {
		return nil
	}
	return res
}

func sortItems(n int, m int, group []int, beforeItems [][]int) (res []int) {
	for i := range group {
		if group[i] == -1 {
			group[i], m = m, m+1
		}
	}

	graph := makeGraph(m, beforeItems, func(node int) int { return group[node] })
	if g := graph.topsort(func(i, j int) bool { return i < j }); g != nil {
		index_of := make([]int, m)
		for i, grp := range g {
			index_of[grp] = i
		}
		graph = makeGraph(n, beforeItems, func(node int) int { return node })
		res = graph.topsort(func(i, j int) bool {
			return index_of[group[i]] < index_of[group[j]]
		})
	}

	return res
}

func main() {}
