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

func isValidBSTHelper(minValue, maxValue int, root *TreeNode) bool {

	if root == nil {
		return true
	}

	if root.Val <= minValue || root.Val >= maxValue {
		return false
	}

	leftRes := isValidBSTHelper(minValue, root.Val, root.Left)
	rightRes := isValidBSTHelper(root.Val, maxValue, root.Right)

	return leftRes && rightRes

}

func isValidBST(root *TreeNode) bool {

	return isValidBSTHelper(math.MinInt, math.MaxInt, root)

}
