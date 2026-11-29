func checkValidString(s string) bool {
    leftMin, leftMax := 0, 0
	for _, r := range s { 
		if r == '(' { 
			leftMin++
			leftMax++
		} else if r == ')' { 
			leftMin--
			leftMax--
		} else { 
			leftMin--
			leftMax++
		}
		
		if leftMax < 0 { 
			return false
		}

		if leftMin < 0 { 
			leftMin = 0
		}
	}

	return leftMin == 0
}
