func insert(intervals [][]int, newInterval []int) [][]int {
    res := [][]int{}

	for i, in := range intervals { 
		if newInterval[1] < in[0] { 
			res = append(res, newInterval)
			return append(res, intervals[i:]...)
		} else if newInterval[0] > in[1] { 
			res = append(res, in)
		} else { 
			newInterval = []int{min(newInterval[0], in[0]), max(newInterval[1], in[1])}
		}
	} 

	res = append(res, newInterval)
	return res
}
