func maxAreaOfIsland(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
    directions := [4][2]int{{0,1}, {0,-1}, {1,0}, {-1,0}}
	res := 0
	var dfs func(i, j int) int 
	dfs = func(i, j int) int { 
		if i < 0 || j < 0 || i >= rows || j >= cols || grid[i][j] != 1  { 
			return 0
		}

		grid[i][j] = 0
		sum := 0
		for _, d := range directions { 
			sum += dfs(i + d[0], j + d[1])
		}

		return 1 + sum
	}

	for i := 0; i < rows; i++ { 
		for j := 0; j < cols; j++ { 
			res = max(res, dfs(i, j))
		}
	}

	return res
}
