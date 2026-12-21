package heaps

import (
	"container/heap"
	"math"
)

type MinHeap []int // this is a type not a actually a list a we dont need a pointer here

func (minH MinHeap) Len() int {
	return len(minH)
}

func (minH MinHeap) Less(i, j int) bool {
	return minH[i] < minH[j]
}

func (minH MinHeap) Swap(i, j int) {
	minH[i], minH[j] = minH[j], minH[i]
}

func (minH *MinHeap) Push(x any) {
	*minH = append(*minH, x.(int))
}

func (minH MinHeap) topValue() int {
	return minH[0]
}

func (minH *MinHeap) Pop() any {
	lastElement := (*minH)[len(*minH)-1]
	*minH = (*minH)[:len(*minH)-1]
	return lastElement
}

type MaxHeap []int

func (maxH MaxHeap) Len() int {
	return len(maxH)
}

func (maxH MaxHeap) Less(i, j int) bool {
	return maxH[i] > maxH[j]
}

func (maxH MaxHeap) Swap(i, j int) {
	maxH[i], maxH[j] = maxH[j], maxH[i]
}

func (maxH *MaxHeap) Push(x any) {
	*maxH = append(*maxH, x.(int))
}

func (maxH MaxHeap) topValue() int {
	return maxH[0]
}

func (maxH *MaxHeap) Pop() any {
	lastElement := (*maxH)[len(*maxH)-1]
	*maxH = (*maxH)[:len(*maxH)-1]
	return lastElement
}

type MedianFinder struct {
	maxheap *MaxHeap
	minheap *MinHeap
}

func Constructor() MedianFinder {
	return MedianFinder{
		maxheap: &MaxHeap{},
		minheap: &MinHeap{},
	}
}

func (this *MedianFinder) insertIntoHeaps(num int) {

	if this.maxheap.Len() == 0 {
		heap.Push(this.maxheap, num)
		return
	}

	if num < this.maxheap.topValue() {
		heap.Push(this.maxheap, num)

	} else {
		heap.Push(this.minheap, num)

	}

}

func (this *MedianFinder) balanceHeaps() {

	if math.Abs(float64(this.maxheap.Len()-this.minheap.Len())) > 1 {
		if this.maxheap.Len() > this.minheap.Len() {
			heap.Push(this.minheap, heap.Pop(this.maxheap))
		} else {
			heap.Push(this.maxheap, heap.Pop(this.minheap))
		}
	}
}

func (this *MedianFinder) AddNum(num int) {

	// step 1: insert
	this.insertIntoHeaps(num)

	// step 2: balance
	this.balanceHeaps()

}

func (this *MedianFinder) FindMedian() float64 {

	if this.maxheap.Len() == this.minheap.Len() {
		return (float64(this.maxheap.topValue()) + float64(this.minheap.topValue())) / 2

	} else if this.maxheap.Len() > this.minheap.Len() {
		return float64(this.maxheap.topValue())

	}

	return float64(this.minheap.topValue())

}
