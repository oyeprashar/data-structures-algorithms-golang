package binaryTree

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func getDiameter(root *TreeNode, maxDia []int) int {

	if root == nil {
		return 0
	}

	leftRes := getDiameter(root.Left, maxDia)
	rightRes := getDiameter(root.Right, maxDia)

	// we did not add one because we are counting the edges and not the nodes
	maxDia[0] = max(maxDia[0], leftRes+rightRes)
	return 1 + max(leftRes, rightRes)

}

func diameterOfBinaryTree(root *TreeNode) int {
	maxDia := []int{0}
	getDiameter(root, maxDia)
	return maxDia[0]
}
