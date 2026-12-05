func reverseBits(num int) int {
    n := uint32(num)
	var res uint32 = 0
	for i := 0; i < 32; i++ { 
		bit := (n >> i) & 1
		res |= (bit << (31 - i))
	}

	return int(res)
}