package doublyLinkedList

func reverse(head *DoublyLinkedList) *DoublyLinkedList {

	curr := head
	var nextNode *DoublyLinkedList
	var prev *DoublyLinkedList

	for curr != nil {

		nextNode = curr.Next
		curr.Next = prev
		curr.Prev = nextNode
		prev = curr
		curr = nextNode
	}

	return prev

}
