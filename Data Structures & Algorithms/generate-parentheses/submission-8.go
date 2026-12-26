func generateParenthesis(n int) []string {
	var res []string
	stack := make([]byte, 0, n * 2)

	var dfs func(int, int)
	dfs = func(open, close int) { 
		if open == n && close == n { 
			res = append(res, string(stack))
			return
		}

		if open < n { 
			stack = append(stack, '(')
			dfs(open + 1, close)
			stack = stack[:len(stack) - 1]
		}
		if close < open { 
			stack = append(stack, ')')
			dfs(open, close + 1)
			stack = stack[:len(stack) - 1]
		}
	}

	dfs(0, 0)
	return res
}
