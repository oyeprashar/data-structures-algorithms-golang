package arrays

import "sort"

func fourSum(nums []int, target int) [][]int {

	sort.Ints(nums)
	resSet := make(map[[4]int]struct{})

	for i := range len(nums) - 3 {
		for j := i + 1; j < len(nums)-2; j++ {

			left := j + 1
			right := len(nums) - 1

			for left < right {

				currSum := nums[i] + nums[j] + nums[left] + nums[right]

				if currSum == target {
					currRes := [4]int{nums[i], nums[j], nums[left], nums[right]}
					resSet[currRes] = struct{}{}
					left++
					right--

				} else if currSum < target {
					left++
				} else {
					right--
				}
			}

		}
	}

	res := [][]int{}
	for key := range resSet {
		currRes := []int{key[0], key[1], key[2], key[3]}
		res = append(res, currRes)
	}

	return res
}
