package binaryTree

import "slices"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func levelOrder(root *TreeNode) [][]int {

	if root == nil {
		return [][]int{}
	}

	queue := []*TreeNode{root}

	currLevel := []int{root.Val}
	ordering := [][]int{}

	for len(queue) > 0 {

		// step1 : is to add the currLevel to the ordering

		ordering = append(ordering, slices.Clone(currLevel))
		currLevel = currLevel[:0]

		// step 2 : remove the curr level from the queue
		sizeOfQueue := len(queue)
		for i := 0; i < sizeOfQueue; i++ {
			curr := queue[0]
			queue = queue[1:]

			if curr.Left != nil {
				queue = append(queue, curr.Left)
				currLevel = append(currLevel, curr.Left.Val)
			}

			if curr.Right != nil {
				queue = append(queue, curr.Right)
				currLevel = append(currLevel, curr.Right.Val)
			}
		}

	}

	return ordering
}
