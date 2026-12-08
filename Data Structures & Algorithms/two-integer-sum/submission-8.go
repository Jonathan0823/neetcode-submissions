func twoSum(nums []int, target int) []int {
    numMap := make(map[int]int)

	for i, n := range nums { 
		complement := target - n
		if idx, exist := numMap[complement]; exist { 
			return []int{idx, i}
		}
		numMap[n] = i	
	}

	return []int{}
}
