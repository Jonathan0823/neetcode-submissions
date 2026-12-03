func replaceElements(arr []int) []int {
	maxVal := -1
	res := make([]int, len(arr))
	for i := len(arr) - 1; i >= 0; i-- { 
		res[i] = maxVal
		maxVal = max(maxVal, arr[i])
	}

	return res
}
