package singlyLinkedList

func reverseList(head *LinkedList) *LinkedList {

	var prev *LinkedList
	var nextNode *LinkedList
	curr := head

	for curr != nil {
		nextNode = curr.Next
		curr.Next = prev
		prev = curr
		curr = nextNode
	}

	return prev

}
