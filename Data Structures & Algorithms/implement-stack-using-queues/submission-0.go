type MyStack struct {
	q []int
}

func Constructor() MyStack {
	return MyStack{ q: []int{} }
}

func (this *MyStack) Push(x int) {
	n := len(this.q)
	this.q = append(this.q, x)
	for i := 0; i < n; i++ { 
		first := this.q[0]
		this.q = this.q[1:]
		this.q = append(this.q, first)
	}
}

func (this *MyStack) Pop() int {
	top := this.q[0]
	this.q = this.q[1:]
	return top
}

func (this *MyStack) Top() int {
	return this.q[0]
}

func (this *MyStack) Empty() bool {
	return len(this.q) == 0
}


/**
 * Your MyStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param2 := obj.Pop();
 * param3 := obj.Top();
 * param4 := obj.Empty();
 */
