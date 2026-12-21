package singlyLinkedList

type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

func copyRandomList(head *Node) *Node {

	var cloneHead *Node

	// step 1 : new clone nodes just after the old ones
	curr := head

	for curr != nil {

		newNode := &Node{Val: curr.Val}
		if cloneHead == nil {
			cloneHead = newNode
		}

		nextNode := curr.Next
		curr.Next = newNode
		newNode.Next = nextNode
		curr = nextNode
	}

	// step 2: connect cloned nodes with their cloned next nodes
	curr = head
	for curr != nil {

		if curr.Random != nil {
			curr.Next.Random = curr.Random.Next
		}
		curr = curr.Next.Next

	}

	// step 3 : Disconnect the old and new nodes

	curr = head
	for curr != nil {

		clonedNode := curr.Next
		curr.Next = curr.Next.Next

		if clonedNode.Next != nil {
			clonedNode.Next = clonedNode.Next.Next
		}

		curr = curr.Next
	}

	return cloneHead
}
