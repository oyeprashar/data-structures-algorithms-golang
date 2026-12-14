package singlyLinkedList



/*
	VERY IMPORTANT NOTE ABOUT INPUT :
		* l1 and l2 are already reversed
		* o/p is expected to be reverse (left to right bit) and not normal

 */


func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {

	head1 := l1
	head2 := l2
	var sumHead *ListNode
	var previousNode *ListNode
	carry := 0

	for head1 != nil || head2 != nil {

		var num1 int
		var num2 int

		if head1 != nil {
			num1 = head1.Val
		}

		if head2 != nil {
			num2 = head2.Val
		}

		currentSum := num1 + num2 + carry

		var newNode *ListNode

		if currentSum <= 9 {
			newNode = &ListNode{Val : currentSum, Next : nil}
			carry = 0

		} else {

			newNode = &ListNode{Val : currentSum % 10, Next : nil}
			carry = currentSum / 10

		}

		if sumHead == nil{
			sumHead = newNode
		} else {
			previousNode.Next = newNode
		}

		previousNode = newNode

		if head1 != nil{
			head1 = head1.Next
		}

		if head2 != nil {
			head2 = head2.Next
		}

	}

	if carry > 0 {
		previousNode.Next = &ListNode{Val : carry, Next : nil}
	}

	return sumHead



}