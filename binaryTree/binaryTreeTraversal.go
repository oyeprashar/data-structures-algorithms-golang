package binaryTree

/*
	We passed the pointer to order because since the length was being modified, we 
	need the address to the header to actually change the slice. Else the change
	wont happen
*/

func preorderTraversal(root *Node, order *[]int) {

	if root == nil {
		return
	}

	*order = append(*order, root.Data)
	preorderTraversal(root.Left, order)
	preorderTraversal(root.Right, order)
}

func inorderTraversal(root *Node, order *[]int) {

	// base case
	if root == nil {
		return
	}

	inorderTraversal(root.Left, order)
	*order = append(*order, root.Data)
	inorderTraversal(root.Right, order)
}

func postOrder(root *Node, order *[]int) {

	if root == nil {
		return
	}

	postOrder(root.Left, order)
	postOrder(root.Right, order)
	*order = append(*order, root.Data)

}
