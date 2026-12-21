package heaps

import "container/heap"

func findKthLargest(nums []int, k int) int {

	minHeap := &MinHeap2{}

	for i := 0; i < k; i++ {
		heap.Push(minHeap, nums[i])
	}

	for j := k; j < len(nums); j++ {

		heap.Push(minHeap, nums[j])

		if minHeap.Len() > k {
			heap.Pop(minHeap)
		}
	}

	return minHeap.topValue()

}
