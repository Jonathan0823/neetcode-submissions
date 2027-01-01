func islandPerimeter(grid [][]int) int {
	ROWS, COLS := len(grid), len(grid[0])
	visited := make(map[[2]int]bool)
	dir := [4][2]int{{0,1}, {0, -1}, {1, 0}, {-1, 0}}
	
	var dfs func(i, j int) int
	dfs = func(i, j int) int { 
		if i < 0 || i >= ROWS || j < 0 || j >= COLS || grid[i][j] == 0 { 
			return 1
		}
		if visited[[2]int{i, j}] { 
			return 0
		}

		visited[[2]int{i, j}] = true
		res := 0
		for _, d := range dir { 
			res += dfs(i + d[0], j + d[1])
		}
		return res
	}

	for i := 0; i < ROWS; i++ { 
		for j := 0; j < COLS; j++ { 
			if grid[i][j] == 1 { 
				return dfs(i, j)
			}
		}
	}

	return 0
}
