package binarySearchTree

/**
 * Definition for a binary tree node.
type TreeNode struct {
      Val int
      Left *TreeNode
      Right *TreeNode
  }
 */

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func smallestInRightBranch(root *TreeNode) *TreeNode {

	curr := root
	for curr.Left != nil {
		curr = curr.Left
	}

	return curr

}
func deleteNode(root *TreeNode, key int) *TreeNode {

	if root == nil {
		return nil
	}

	if key < root.Val {
		root.Left = deleteNode(root.Left, key)
	} else if key > root.Val {
		root.Right =  deleteNode(root.Right, key)
	} else{
		// We found the target node that we want to delete

		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		}

		// both left and right are present
		// in this case replace the node with the smallest in the right branch and delte that node
		smallestInRightBranch := smallestInRightBranch(root.Right)
		root.Val = smallestInRightBranch.Val
		root.Right = deleteNode(root.Right, smallestInRightBranch.Val)

	}

	return root

}
