func checkInclusion(s1 string, s2 string) bool {
	if len(s2) < len(s1) { 
		return false
	}
	
	var s1Cnt, s2Cnt [26]int

	for i := range s1 { 
		s1Cnt[s1[i] - 'a']++
		s2Cnt[s2[i] - 'a']++
	}
	if s1Cnt == s2Cnt { 
		return true
	}

	for i := len(s1); i < len(s2); i++ { 
		s2Cnt[s2[i - len(s1)] - 'a']--
		s2Cnt[s2[i] - 'a']++
		if s1Cnt == s2Cnt { 
			return true
		}
	}

	return false
}
