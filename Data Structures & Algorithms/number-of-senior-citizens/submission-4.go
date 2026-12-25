func countSeniors(details []string) int {
    res := 0
	for _, d := range details { 
		if n, _ := strconv.Atoi(d[11:13]); n > 60 { 
			res++
		}
	}
	return res
}