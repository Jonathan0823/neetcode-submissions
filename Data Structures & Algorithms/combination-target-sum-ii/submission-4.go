func combinationSum2(candidates []int, target int) [][]int {
	var res [][]int
	stack := []int{}
	sort.Ints(candidates)

	var dfs func(i, total int)
	dfs = func(i, total int) { 
		if total == target { 
			res = append(res, append([]int{}, stack...))
			return
		}

		if i == len(candidates) || total > target { 
			return 
		}
		
		stack = append(stack, candidates[i])
		dfs(i + 1, total + candidates[i])
		stack = stack[:len(stack) - 1]
		for i + 1 < len(candidates) && candidates[i+1] == candidates[i] { 
			i++
		}
		dfs(i + 1, total)
	}

	dfs(0, 0)
	return res
}
