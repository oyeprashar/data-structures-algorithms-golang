package main

/*
	using this file as a playground
*/

import (
	"data-structures-algorithms-golang/binarySearch"
	"fmt"
	"container/heap"
)

type minHeap []int

func (h minHeap) Len() int {
	return len(h)
}

func (h minHeap) Less(i, j int) bool {
	return h[i] < h[j]
}


func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]

}

// This is changing the header so we need pointer to make actual changes
func (h *minHeap) Push (x any) {
	*h = append(*h, x.(int))
}

// This is changing the header so we need pointer to make actual changes
func (h *minHeap) Pop () any {

	length = len(*h)
	topValue = (*h)[length - 1]
	*h = (*h)[:length - 1]
	return topValue


}







func main() {

	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	searchRes := binarySearch.BinarySearch(0, len(arr)-1, arr, 11)

	fmt.Println(searchRes)

}
