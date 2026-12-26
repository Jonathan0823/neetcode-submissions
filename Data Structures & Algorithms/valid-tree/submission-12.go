func validTree(n int, edges [][]int) bool {
	if len(edges) != n - 1 { 
		return false
	} 
    parent := make([]int, n)
	size := make([]int, n)

	for i := 0; i < n; i++ { 
		parent[i] = i
		size[i] = 1
	}

	var find func(int) int
	find = func(x int) int { 
		if parent[x] != x { 
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	for _, e := range edges { 
		rootU, rootV := find(e[0]), find(e[1])
		if rootU == rootV { 
			return false
		}

		if size[rootV] > size[rootU] { 
			rootU, rootV = rootV, rootU
		}
		parent[rootV] = rootU
		size[rootU] += size[rootV]
		n--		
	}
	return n == 1
}
