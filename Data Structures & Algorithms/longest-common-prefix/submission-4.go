func longestCommonPrefix(strs []string) string {
    commonPrefix := strs[0]
	for _, s := range strs[1:] { 
		for !strings.HasPrefix(s, commonPrefix) && len(commonPrefix) >= 0 { 
			commonPrefix = commonPrefix[:len(commonPrefix) - 1]
		}
	}

	return commonPrefix
}
