package heaps

type MinHeap2 []int

func (h MinHeap2) Len() int {
	return len(h)
}

func (h MinHeap2) Less(i, j int) bool {
	return h[i] < h[j]
}

// topValue : this is not an interface func, this is what we defined
func (h MinHeap2) topValue() int {
	return h[0]
}

func (h MinHeap2) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

}

// This is changing the header so we need pointer to make actual changes
func (h *MinHeap2) Push(x any) {
	*h = append(*h, x.(int))
}

// This is changing the header so we need pointer to make actual changes
func (h *MinHeap2) Pop() any {

	length := len(*h)
	topValue := (*h)[length-1]
	*h = (*h)[:length-1]
	return topValue

}

type MaxHeap2 []int

func (h MaxHeap2) Len() int {
	return len(h)
}

func (h MaxHeap2) Less(i, j int) bool {
	return h[i] > h[j]
}

func (h MaxHeap2) topValue() int {
	return h[0]
}

func (h MaxHeap2) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

}

// This is changing the header so we need pointer to make actual changes
func (h *MaxHeap2) Push(x any) {
	*h = append(*h, x.(int))
}

// This is changing the header so we need pointer to make actual changes
func (h *MaxHeap2) Pop() any {

	length := len(*h)
	topValue := (*h)[length-1]
	*h = (*h)[:length-1]
	return topValue

}
