func containsNearbyDuplicate(nums []int, k int) bool {
	numMap := make(map[int]int, len(nums))

	for i, n := range nums { 
		if idx, exist := numMap[n]; exist && (i - idx) <= k { 
			return true
		}
		numMap[n] = i
	}

	return false
}
