func characterReplacement(s string, k int) int {
	var charCount [26]int
	l, maxF, res := 0, 0, 0

	for r, val := range s { 
		charCount[val - 'A']++
		maxF = max(maxF, charCount[val - 'A'])
		for (r - l + 1) - maxF > k { 
			charCount[s[l] - 'A']--
			l++
		}
		res = max(res, r - l + 1)
	}

	return res
}
