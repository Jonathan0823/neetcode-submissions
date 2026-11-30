func merge(intervals [][]int) [][]int {
	sort.Slice(intervals, func(i, j int) bool { 
		return intervals[i][0] < intervals[j][0]
	})

	res := [][]int{intervals[0]}
	for i := 1; i < len(intervals); i++ { 
		if res[len(res)-1][1] < intervals[i][0] { 
			res = append(res, intervals[i])
		} else { 
			res[len(res)-1][0] = min(res[len(res)-1][0], intervals[i][0])
			res[len(res)-1][1] = max(res[len(res)-1][1], intervals[i][1])
		}
	}
	return res
}
