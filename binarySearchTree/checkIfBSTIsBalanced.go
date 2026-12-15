package binarySearchTree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

import "math"

func isbalanceddHelper(root *TreeNode, res *bool) int {

	if root == nil {
		return 0
	}

	leftHeight := isbalanceddHelper(root.Left, res)
	rightHeight := isbalanceddHelper(root.Right, res)

	if math.Abs(float64(leftHeight-rightHeight)) > 1 {
		*res = false
	}

	return 1 + max(leftHeight, rightHeight)

}

func isBalanced(root *TreeNode) bool {

	res := true
	isbalanceddHelper(root, &res)
	return res

}
