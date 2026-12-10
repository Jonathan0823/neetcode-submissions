func findTargetSumWays(nums []int, target int) int {
	dp := make(map[[2]int]int)

    var backtrack func(i, curSum int) int
	backtrack = func(i, curSum int) int { 
		if i == len(nums) { 
			if curSum == target { 
				return 1
			}
			return 0
		}

		if val, exist := dp[[2]int{i, curSum}]; exist { 
			return val
		}

		dp[[2]int{i, curSum}] = backtrack(i+1, curSum + nums[i]) + backtrack(i+1, curSum - nums[i])

		return dp[[2]int{i, curSum}]
	}
	

	return backtrack(0, 0)
}
