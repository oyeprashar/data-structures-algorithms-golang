package binaryTree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

import (
	"data-structures-algorithms-golang/binarySearchTree"
	"math"
)

func isbalanceddHelper(root *binarySearchTree.TreeNode, res *bool) int {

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

func isBalanced(root *binarySearchTree.TreeNode) bool {

	res := true
	isbalanceddHelper(root, &res)
	return res

}
