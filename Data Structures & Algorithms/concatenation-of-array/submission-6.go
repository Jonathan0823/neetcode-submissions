func getConcatenation(nums []int) []int {
    res := make([]int, len(nums) * 2)
	for i, n := range nums { 
		res[i] = n
		res[i + len(nums)] = n
	}

	return res
}
