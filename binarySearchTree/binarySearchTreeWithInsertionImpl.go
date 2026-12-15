package binarySearchTree

type BinarySearchTreeNode struct {
	Data  int
	Left  *BinarySearchTreeNode
	Right *BinarySearchTreeNode
}


func Insert(root *BinarySearchTreeNode, newValue int) *BinarySearchTreeNode {

	if root == nil {
		return &BinarySearchTreeNode{Data : newValue}
	}


	if newValue < root.Data {
		root.Left = Insert(root.Left, newValue)
	}


	if newValue >= root.Data {
		root.Right = Insert(root.Right, newValue)
	}

	return root

}


