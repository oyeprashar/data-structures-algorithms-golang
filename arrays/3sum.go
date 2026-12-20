package arrays

import (
	"sort"
)

func threeSum(nums []int) [][]int {

	sort.Ints(nums)
	res := make(map[[3]int]struct{})

	for i := range len(nums) - 2 {

		left := i + 1
		right := len(nums) - 1

		for left < right {

			currSum := nums[i] + nums[left] + nums[right]

			if currSum == 0 {
				newRes := [3]int{nums[i], nums[left], nums[right]}
				res[newRes] = struct{}{}
				left++
				right--

			} else if currSum < 0 {
				left++
			} else {
				right--
			}
		}
	}

	finalRes := [][]int{}
	for key := range res {
		values := []int{key[0], key[1], key[2]}
		finalRes = append(finalRes, values)
	}

	return finalRes
}
