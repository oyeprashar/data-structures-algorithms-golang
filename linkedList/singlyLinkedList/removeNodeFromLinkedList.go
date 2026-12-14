package singlyLinkedList

func findPrevAndNext(head *ListNode, targetData int) (*ListNode, *ListNode) {

	var prevNode *ListNode
	var nextNode *ListNode
	curr := head

	for curr != nil {

		if curr.Val == targetData {
			nextNode = curr.Next
			return prevNode, nextNode
		}

		prevNode = curr
		curr = curr.Next
	}

	return nil, nil

}

func removeTargetNode(head *ListNode, n int) *ListNode {

	prevNode, nextNode := findPrevAndNext(head, n)

	if prevNode == nil && nextNode == nil {

		if head != nil && head.Val == n {
			return nil
		}

		return head
	}

	// head
	if prevNode == nil {
		head = head.Next
		return head
	} else if nextNode == nil { // last node
		prevNode.Next = nil
		return head
	}

	// somewhere between the head and tail
	prevNode.Next = nextNode
	return head

}
