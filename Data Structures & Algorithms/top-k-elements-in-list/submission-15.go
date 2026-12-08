func topKFrequent(nums []int, k int) []int {
	numCount := make([][]int, len(nums) + 1)
	numMap := make(map[int]int)
	res := []int{}
	for _, n := range nums{ 
		numMap[n]++
	}

	for n, count := range numMap { 
		numCount[count] = append(numCount[count], n)
	}

	for i := len(numCount) - 1; i >= 0; i-- { 
		for _, val := range numCount[i] { 
			res = append(res, val)
			if len(res) == k { 
				return res
			}
		}
	}

	return res
}
