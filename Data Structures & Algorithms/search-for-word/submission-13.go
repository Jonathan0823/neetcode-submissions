func exist(board [][]byte, word string) bool {
	if len(board) == 0 || len(board[0]) == 0 || len(word) == 0 {
		return false
	}
	rows, cols := len(board), len(board[0])

	var dfs func(r, c, i int) bool
	dfs = func(r, c, i int) bool { 
		if i == len(word) { 
			return true
		}

		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != word[i] { 
			return false
		}

		temp := board[r][c]
		board[r][c] = '#'
		res :=  dfs(r + 1, c, i + 1) || dfs(r - 1, c, i + 1) || dfs(r, c + 1, i + 1) || dfs(r, c - 1, i + 1)
		board[r][c] = temp
		return res
	}

	for r := range rows { 
		for c := range cols { 
			if dfs(r,c, 0) { 
				return true
			}
		}
	}

	return false
}
