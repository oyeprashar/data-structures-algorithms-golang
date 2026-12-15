package binarySearchTree

func getKthSmallest(root *TreeNode, count *int) int {

	if root == nil {
		return -1
	}

	leftRes := getKthSmallest(root.Left, count)

	if leftRes != -1 {
		return leftRes
	}

	*count--
	if *count == 0 {
		return root.Val
	}

	rightRes := getKthSmallest(root.Right, count)
	return rightRes

}

func kthSmallest(root *TreeNode, k int) int {
	return getKthSmallest(root, &k)
}
