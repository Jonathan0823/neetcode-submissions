func subsetXORSum(nums []int) int {
	var dfs func(int, int) int
	dfs = func (i, currentXOR int) int { 
		if i == len(nums) { 
			return currentXOR
		}
		return dfs(i + 1, currentXOR ^ nums[i]) + dfs(i + 1, currentXOR)
	}

	return dfs(0, 0)
}

