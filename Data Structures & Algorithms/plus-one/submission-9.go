func plusOne(digits []int) []int {
    for i := len(digits) - 1; i >= 0; i-- { 
		if digits[i] == 9 { 
			digits[i] = 0
		} else { 
			digits[i] += 1
			return digits
		}
	}

	res := make([]int, len(digits) + 1)
	res[0] = 1
	return res
}
