package arrays

func nextGreaterElement(nums1 []int, nums2 []int) []int {

	stack := []int{}
	ans := make([]int, len(nums2))
	valueToIndexMap := make(map[int]int)

	for i := len(nums2) - 1; i >= 0; i-- {

		valueToIndexMap[nums2[i]] = i

		// pop all the smaller elements from the stack
		for len(stack) > 0 && stack[len(stack)-1] <= nums2[i] {
			stack = stack[:len(stack)-1]
		}

		if len(stack) == 0 {
			ans[i] = -1
		} else {
			ans[i] = stack[len(stack)-1]
		}

		stack = append(stack, nums2[i])

	}

	res := []int{}

	for i := range len(nums1) {

		idx := valueToIndexMap[nums1[i]]
		res = append(res, ans[idx])

	}

	return res
}
