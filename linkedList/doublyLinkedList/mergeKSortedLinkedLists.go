package doublyLinkedList

import "container/heap"

type ListNode struct {
	 Val  int
	 Next *ListNode
 }



type MinHeap []*ListNode

func (h MinHeap) Len() int {
	return len(h)
}



func (h *MinHeap) Push (x any) {
	*h = append(*h, x.(*ListNode))
}


func (h MinHeap) Swap (i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h MinHeap) Less (i, j int) bool {
	return h[i].Val < h[j].Val
}

func (h *MinHeap) Pop() any {
	// remove the last index
	lastValue := (*h)[len(*h) - 1]
	*h = (*h)[:len(*h) - 1]
	return lastValue
}

// we need to implement min heap over linkedlist for this to work

func mergeKLists(lists []*ListNode) *ListNode {

	minHeap := &MinHeap{}
	for i := range len(lists) {

		if lists[i] != nil{
			heap.Push(minHeap, lists[i])
		}

	}

	var newHead *ListNode
	var prev *ListNode


	for minHeap.Len() > 0 {

		topNode := heap.Pop(minHeap).(*ListNode)
		newNode := &ListNode{Val : topNode.Val}

		if newHead == nil {
			newHead = newNode
			prev = newNode
		} else{
			prev.Next = newNode
		}


		prev = newNode

		if topNode.Next != nil{
			heap.Push(minHeap, topNode.Next)
		}
	}
	return newHead

}

