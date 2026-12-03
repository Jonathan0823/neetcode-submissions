func isSubsequence(s string, t string) bool {
	if len(s) == 0 { 
		return true
	}

	i1 := 0
	for i := range t { 
		if s[i1] == t[i] { 
			i1++
			if i1 == len(s) { 
				return true
			}
		}
	}
	
	return false
}
