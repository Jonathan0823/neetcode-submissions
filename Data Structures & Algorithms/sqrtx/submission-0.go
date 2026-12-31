func mySqrt(x int) int {
	l, r  := 0, x
	res := 0

	for l <= r { 
		m := l + (r - l)/2
		if m * m == x { 
			return m
		}

		if m * m < x {
			l = m + 1 
			res = m
		} else { 
			r = m - 1
		}
	}

	return res
}
