package binaryTree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func getHeight(root *TreeNode) int {

	if root == nil {
		return 0
	}

	leftRes := getHeight(root.Left)
	rightRes := getHeight(root.Right)
	return 1 + max(leftRes, rightRes)

}

// height of the binary tree and depth are the same thing
func maxDepth(root *TreeNode) int {

	return getHeight(root)

}
