package main

/*
	using this file as a playground
*/

import (
	"data-structures-algorithms-golang/binarySearch"
	"fmt"
)

import "container/heap"

// Implement max heap over the dictionary and

type charFreq struct {
	char string
	freq int
}

type maxHeap []charFreq

// implement heap over this struct

func (h maxHeap) Len() int {
	return len(h)

}

func (h maxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h maxHeap) Less(i, j int) bool {
	return h[i].freq > h[j].freq

}

func (h *maxHeap) Pop() any {
	length := len(*h)
	lastValue := (*h)[length-1]
	*h = (*h)[:length-1]
	return lastValue

}

func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(charFreq))

}

func reorganizeString(s string) string {
	mp := make(map[string]int)
	for i := 0; i < len(s); i++ {
		mp[string(s[i])]++
	}

	maxheap := &maxHeap{}

	for char, freq := range mp {
		currElement := charFreq{char: char, freq: freq}
		heap.Push(maxheap, currElement)
	}

	res := ""
	for maxheap.Len() > 1 {

		top1 := heap.Pop(maxheap).(charFreq)
		top2 := heap.Pop(maxheap).(charFreq)

		res += top1.char
		res += top2.char

		if top1.freq-1 > 0 {
			top1.freq--
			heap.Push(maxheap, top1)
		}

		if top2.freq-1 > 0 {
			top2.freq--
			heap.Push(maxheap, top2)
		}

	}

	if maxheap.Len() < 0 {

		if maxheap[0].freq > 1 {
			return ""
		}

		res += maxheap[0].char

	}

	return res

}

func main() {

	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	searchRes := binarySearch.BinarySearch(0, len(arr)-1, arr, 11)

	fmt.Println(searchRes)

}
