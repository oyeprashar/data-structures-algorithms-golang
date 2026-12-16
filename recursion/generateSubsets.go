package recursion

import "slices"

func generateSubsets(currIndex int, nums []int, res *[][]int, currSet []int) {

	if currIndex == len(nums) {
		*res = append(*res, slices.Clone(currSet))
		return
	}

	currSet = append(currSet, nums[currIndex]) // choosing
	generateSubsets(currIndex+1, nums, res, currSet)
	currSet = currSet[:len(currSet)-1]
	generateSubsets(currIndex+1, nums, res, currSet) // not choosing

}

func subsets(nums []int) [][]int {

	res := [][]int{}
	generateSubsets(0, nums, &res, []int{})
	return res

}
