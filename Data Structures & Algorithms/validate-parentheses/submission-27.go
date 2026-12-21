func isValid(s string) bool {
	if len(s) % 2 != 0 { 
		return false
	}
    stack := []rune{}
	pairs := map[byte]byte{
		'}':'{',
		']':'[',
		')':'(', 
	}

	for _, r := range s { 
		if opening, exist :=  pairs[byte(r)]; exist { 
			if len(stack) < 1 || byte(stack[len(stack) - 1]) != opening  { 
				return false
			}
			stack = stack[:len(stack) - 1]
		} else { 
			stack = append(stack, r)
		}
	}

	return len(stack) == 0
}
