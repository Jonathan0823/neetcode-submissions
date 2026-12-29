func findRedundantConnection(edges [][]int) []int {
	parent := make([]int, len(edges) + 1)
	rank := make([]int, len(edges) + 1)
	for i := range edges { 
		parent[i] = i
		rank[i] = 1
	}

    var find func(int) int
	find = func(x int) int { 
		if parent[x] != x { 
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	union := func(x, y int) bool { 
		rootX, rootY := find(x), find(y)
		if rootX == rootY { 
			return false
		}

		if rank[rootX] < rank[rootY] { 
			rootX, rootY = rootY, rootX
		}
		parent[rootY] = rootX
		rank[rootX] += rootY
		return true
	}

	var res []int

	for _, e := range edges { 
		if !union(e[0], e[1]) { 
			res = e
		}
	}
	return res
}

