func replaceElements(arr []int) []int {
	maxVal := arr[len(arr) - 1]
	res := make([]int, len(arr))
	res[len(res) - 1] = -1
	for i := len(arr) - 2; i >= 0; i-- { 
		res[i] = maxVal
		maxVal = max(maxVal, arr[i])
	}

	return res
}
