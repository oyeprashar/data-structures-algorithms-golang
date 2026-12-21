package heaps

type MinHeap []int

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i] < h[j]
}

// topValue : this is not an interface func, this is what we defined
func (h MinHeap) topValue() int {
	return h[0]
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

}

// This is changing the header so we need pointer to make actual changes
func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

// This is changing the header so we need pointer to make actual changes
func (h *MinHeap) Pop() any {

	length := len(*h)
	topValue := (*h)[length-1]
	*h = (*h)[:length-1]
	return topValue

}

type MaxHeap []int

func (h MaxHeap) Len() int {
	return len(h)
}

func (h MaxHeap) Less(i, j int) bool {
	return h[i] > h[j]
}

func (h MaxHeap) topValue() int {
	return h[0]
}

func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

}

// This is changing the header so we need pointer to make actual changes
func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(int))
}

// This is changing the header so we need pointer to make actual changes
func (h *MaxHeap) Pop() any {

	length := len(*h)
	topValue := (*h)[length-1]
	*h = (*h)[:length-1]
	return topValue

}
