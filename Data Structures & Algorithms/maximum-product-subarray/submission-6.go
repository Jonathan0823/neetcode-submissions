func maxProduct(nums []int) int {
    curMax, curMin := nums[len(nums) - 1], nums[len(nums) - 1]
	res := nums[len(nums) - 1]
	for i := len(nums) - 2; i >= 0; i-- { 
		tempMax := max(nums[i], nums[i] * curMax, nums[i] * curMin)
		curMin = min(nums[i], nums[i] * curMax, nums[i] * curMin)
		curMax = tempMax
		res = max(res, curMax)
	}
	
	return res
}
