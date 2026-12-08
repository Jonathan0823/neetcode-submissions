func wordBreak(s string, wordDict []string) bool {
    dp := make([]bool, len(s) + 1)
	dp[len(s)] = true

	for i := len(s) - 1; i >= 0; i-- { 
		for _, d := range wordDict { 
			if i + len(d) <= len(s) && s[i:i+len(d)] == d { 
				dp[i] = dp[i + len(d)]
			}
			if dp[i] { 
				break
			}
		}
	}

	return dp[0]
}
