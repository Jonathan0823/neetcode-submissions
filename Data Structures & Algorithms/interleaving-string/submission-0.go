func isInterleave(s1 string, s2 string, s3 string) bool {
    if len(s1) + len(s2) != len(s3) { 
		return false
	}

	m, n := len(s1), len(s2)
	dp := make([][]int, m+1)
	for i := range dp { 
		dp[i] = make([]int, n + 1)
		for j := range dp[i] { 
			dp[i][j] = -1
		}
	}

	var dfs func(i, j int) bool
	dfs = func(i, j int) bool { 
		if i == m && j == n { 
			return true
		}

		if dp[i][j] != -1 { 
			return dp[i][j] == 1
		}

		if i < m && s1[i] == s3[i + j] && dfs(i + 1, j) { 
			dp[i][j] = 1
			return true
		}
		if j < n && s2[j] == s3[i + j] && dfs(i, j + 1) { 
			dp[i][j] = 1
			return true
		}
		dp[i][j] = 0
		return false
	}

	return dfs(0, 0)
}
