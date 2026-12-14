func spiralOrder(matrix [][]int) []int {
    res := []int{}
	if len(matrix) == 0 || len(matrix[0]) == 0 { 
		return res
	}

	l, r, t, b := 0, len(matrix[0]), 0, len(matrix)

	for l < r && t < b { 
		for i := l; i < r; i++ { 
			res = append(res, matrix[t][i])
		}
		t++

		for i := t; i < b; i++ { 
			res = append(res, matrix[i][r - 1])
		}
		r--

		if !(l < r && t < b) { 
			break
		}

		for i := r - 1; i >= l; i-- { 
			res = append(res, matrix[b - 1][i])
		}
		b--

		for i := b - 1; i >= t; i-- {
			res = append(res, matrix[i][l])
		}
		l++
	}

	return res
}
