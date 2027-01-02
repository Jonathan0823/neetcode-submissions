func subsetXORSum(nums []int) int {
	subsets := [][]int{}
	stack := []int{}

	var dfs func(int)
	dfs = func (i int) { 
		if i == len(nums) { 
			subsets = append(subsets, append([]int{}, stack...))
			return
		}

		stack = append(stack, nums[i])
		dfs(i + 1)
		stack = stack[:len(stack) - 1]
		dfs(i + 1)
	}

	dfs(0)
	res := 0
	for _, s := range subsets {
		xor := 0 
		for _, n := range s { 
			xor ^= n
		}
		res += xor
	}

	return res
}

