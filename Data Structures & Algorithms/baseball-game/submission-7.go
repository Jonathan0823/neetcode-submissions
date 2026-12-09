func calPoints(operations []string) int {
	stack := []int{}
	for _, o := range operations { 
		switch o { 
			case "+":
				x, y := stack[len(stack) - 2], stack[len(stack) - 1]
				stack = append(stack, x + y)
			case "C":
				stack = stack[:len(stack) - 1]
			case "D":
				x := stack[len(stack) - 1]
				stack = append(stack, x * 2)
			default:
				num, _ := strconv.Atoi(o)
				stack = append(stack, num)
		}
	}

	res := 0
	for _, n := range stack { 
		res += n
	}

	return res
}
