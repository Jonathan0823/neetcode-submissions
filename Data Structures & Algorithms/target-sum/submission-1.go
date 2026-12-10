func findTargetSumWays(nums []int, target int) int {
    dp := make([]map[int]int, len(nums) + 1)

	for i := 0; i <= len(nums); i++ { 
		dp[i] = make(map[int]int)
	}

	dp[0][0] = 1

	for i := 0; i < len(nums); i++ { 
		for total, count := range dp[i] { 
			dp[i + 1][total + nums[i]] += count
			dp[i + 1][total - nums[i]] += count
		}
	}

	return dp[len(nums)][target]
}
