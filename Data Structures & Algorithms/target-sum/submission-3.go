func findTargetSumWays(nums []int, target int) int {
    dp := make(map[int]int)
	dp[0] = 1

	for _, n := range nums { 
		nextDp := make(map[int]int)
		for total, count := range dp { 
			nextDp[total + n] += count
			nextDp[total - n] += count
		}
		dp = nextDp
	}

	return dp[target]
}
