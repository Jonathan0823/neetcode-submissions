func countSubstrings(s string) int {
	cnt := 0
	countFromMiddle := func(l, r int) { 
		for l >= 0 && r < len(s) && s[l] == s[r] { 
			cnt++
			l--
			r++
		}
	}

	for i := range s { 
		countFromMiddle(i, i)
		countFromMiddle(i, i + 1)
	}

	return cnt
}
