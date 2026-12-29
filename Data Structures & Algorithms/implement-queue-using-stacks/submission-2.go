type MyQueue struct {
	in []int
	out []int
}

func Constructor() MyQueue {
	return MyQueue{
		in: []int{},
		out: []int{},
	}
}

func (this *MyQueue) Push(x int) {
	this.in = append(this.in, x)
}

func (this *MyQueue) Pop() int {
	this.Peek()

	x := this.out[len(this.out) - 1]
	this.out = this.out[:len(this.out) - 1]
	return x
}

func (this *MyQueue) Peek() int {
	if len(this.out) == 0 { 
		for len(this.in) > 0 { 
			top := this.in[len(this.in) - 1]
			this.in = this.in[:len(this.in) - 1]
			this.out = append(this.out, top)
		}
	}

	return this.out[len(this.out) - 1]
}

func (this *MyQueue) Empty() bool {
	return len(this.in) == 0 && len(this.out) == 0
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Peek();
 * param4 := obj.Empty();
 */
