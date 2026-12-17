func groupAnagrams(strs []string) [][]string {
	if len(strs) == 1 { 
		return [][]string{strs}
	}
	anagramMap := make(map[[26]int][]string)
	for _, s := range strs { 
		var count [26]int
		for _, r := range s { 
			count[r - 'a']++
		}
		anagramMap[count] = append(anagramMap[count], s)
	}
	var res [][]string
	for _, val := range anagramMap { 
		res = append(res, val)
	}

	return res
}
