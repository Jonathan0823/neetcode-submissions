func maxSubArray(nums []int) int {
    maxSum, curSum := nums[0], 0
	for _, n := range nums { 
		if curSum < 0 { 
			curSum = 0
		}

		curSum += n
		maxSum = max(maxSum, curSum)
	}
	return maxSum
}
