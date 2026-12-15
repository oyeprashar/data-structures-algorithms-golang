package binaryTree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root, node1, node2 *TreeNode) *TreeNode {

	if root == nil {
		return nil
	}

	if root == node1 || root == node2 {
		return root
	}

	leftRes := lowestCommonAncestor(root.Left, node1, node2)
	rightRes := lowestCommonAncestor(root.Right, node1, node2)

	if leftRes != nil && rightRes != nil {
		return root
	}

	if leftRes == nil {
		return rightRes
	}

	return leftRes

}
