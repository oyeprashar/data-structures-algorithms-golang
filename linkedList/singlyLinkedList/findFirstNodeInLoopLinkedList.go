package singlyLinkedList

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func detectCycleAndGetNode(head *ListNode) (bool, *ListNode) {

	fast := head
	slow := head

	for slow != nil && fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next

		if fast == slow {
			return true, fast
		}
	}

	return false, nil

}
func detectCycle(head *ListNode) *ListNode {

	isCyclic, nodeInCycle := detectCycleAndGetNode(head)

	if isCyclic == false {
		return nil
	}

	curr := head

	for curr != nodeInCycle {
		curr = curr.Next
		nodeInCycle = nodeInCycle.Next
	}

	return curr

}
