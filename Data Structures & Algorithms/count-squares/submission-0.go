type CountSquares struct {
    countMap map[int]map[int]int
}

func Constructor() CountSquares {
    return CountSquares{ 
		countMap: make(map[int]map[int]int),
	}
}

func (this *CountSquares) Add(point []int)  {
    x, y := point[0], point[1]
	if this.countMap[x] == nil { 
		this.countMap[x] = make(map[int]int)
	}
	this.countMap[x][y]++
}

func (this *CountSquares) Count(point []int) int {
    res := 0
	x1, y1 := point[0], point[1]

	for y2 := range this.countMap[x1] { 
		side := y2 - y1
		if side == 0 { 
			continue
		}

		x3, x4 := x1 + side, x1 - side

		if _, exist := this.countMap[x3]; exist { 
			res += this.countMap[x1][y2] * this.countMap[x3][y1] * this.countMap[x3][y2]
		}

		if _, exist := this.countMap[x4]; exist { 
			res += this.countMap[x1][y2] * this.countMap[x4][y1] * this.countMap[x4][y2]
		}
	}

	return res
}
