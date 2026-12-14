func isValidSudoku(board [][]byte) bool {
	var rows, cols, squares [9][9]bool
	
	for r := 0; r < 9; r++ { 
		for c := 0; c < 9; c++ { 
			val := board[r][c]
			if val == '.' { 
				continue
			}

			idx := val - '1'
			squareIdx := (r / 3) * 3 + (c/3)
			if rows[r][idx] || cols[c][idx] || squares[squareIdx][idx] { 
				return false
			}

			rows[r][idx], cols[c][idx], squares[squareIdx][idx] = true, true, true
		}
	}

	return true
}
