func minEatingSpeed(piles []int, h int) int {
	var getTime func(speed int) int
	getTime = func(speed int) int { 
		time := 0
		for _, p := range piles { 
			time += (p + speed - 1)/ speed
		}
		return time
	}
	maxSpeed := piles[0]
	for _, p := range piles[1:] { 
		maxSpeed = max(maxSpeed, p)
	}

	l, r := 1, maxSpeed
	res := maxSpeed
	for l <= r { 
		m := l +(r-l)/2
		if getTime(m) <= h { 
			res = min(res, m)
			r = m - 1
		} else { 
			l = m + 1
		}
	}

	return res
}
