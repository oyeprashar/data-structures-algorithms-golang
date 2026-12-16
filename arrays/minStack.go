package arrays

type MinStack struct {
	elements    []int
	minElements []int
}

func Constructor() MinStack {
	return MinStack{
		elements:    []int{},
		minElements: []int{},
	}

}

func (this *MinStack) Push(value int) {
	this.elements = append(this.elements, value)

	if len(this.minElements) == 0 || value <= this.minElements[len(this.minElements)-1] {
		this.minElements = append(this.minElements, value)
	}

}

func (this *MinStack) Pop() {

	if len(this.elements) == 0 {
		return
	}

	poppedElement := this.elements[len(this.elements)-1]
	this.elements = this.elements[:len(this.elements)-1]

	if poppedElement == this.minElements[len(this.minElements)-1] {
		this.minElements = this.minElements[:len(this.minElements)-1]
	}

}

func (this *MinStack) Top() int {

	if len(this.elements) == 0 {
		return -1
	}

	return this.elements[len(this.elements)-1]

}

func (this *MinStack) GetMin() int {

	if len(this.minElements) == 0 {
		return -1
	}

	return this.minElements[len(this.minElements)-1]

}

/**
 * Your MinStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(value);
 * obj.Pop();
 * param_3 := obj.Top();
 * param_4 := obj.GetMin();
 */
