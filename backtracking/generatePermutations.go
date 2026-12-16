package backtracking

import "slices"

func generatePermutations(currIndex int, nums []int, res *[][]int) {

	if currIndex == len(nums) {
		// save we have reached one combination
		*res = append(*res, slices.Clone(nums))
		return
	}

	for i := currIndex; i < len(nums); i++ {
		nums[currIndex], nums[i] = nums[i], nums[currIndex]
		generatePermutations(currIndex+1, nums, res)
		nums[currIndex], nums[i] = nums[i], nums[currIndex]
	}
}

func permute(nums []int) [][]int {

	res := [][]int{}
	generatePermutations(0, nums, &res)
	return res

}
