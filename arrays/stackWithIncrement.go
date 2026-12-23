package arrays

// This was asked at cloudflare

type CustomStack struct {
	stack     []int
	increment []int
	maxSize   int
}

//func Constructor(maxSize int) CustomStack {
//
//	return CustomStack{
//		stack : []int{},
//		increment : []int{},
//		maxSize: maxSize,
//	}
//}

func (this *CustomStack) Push(x int) {

	if len(this.stack) == this.maxSize {
		return
	}
	this.stack = append(this.stack, x)
	this.increment = append(this.increment, 0)
}

func (this *CustomStack) Pop() int {

	if len(this.stack) == 0 {
		return -1
	}

	top := this.stack[len(this.stack)-1]
	this.stack = this.stack[:len(this.stack)-1]
	incr := this.increment[len(this.increment)-1]
	this.increment = this.increment[:len(this.increment)-1]

	if len(this.increment) > 0 {
		this.increment[len(this.increment)-1] += incr
	}

	return top + incr

}

func (this *CustomStack) Increment(k int, val int) {

	if len(this.stack) == 0 {
		return
	}
	index := min(k-1, len(this.stack)-1)
	this.increment[index] += val
}

/**
 * Your CustomStack object will be instantiated and called as such:
 * obj := Constructor(maxSize);
 * obj.Push(x);
 * param_2 := obj.Pop();
 * obj.Increment(k,val);
 */
