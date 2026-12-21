package binarySearch

func binarySearchLc(left, right, target int, nums []int, index *int) {

	if left > right {
		return
	}

	mid := (left + right) / 2

	if nums[mid] >= target {
		// save and move to left to minimize
		*index = mid // writes to the address
		binarySearchLc(left, mid - 1, target, nums, index)
	} else{
		binarySearchLc(mid + 1, right, target, nums, index)
	}

}


func lengthOfLIS(nums []int) int {

	sequence := []int{nums[0]}

	for _, num := range nums {

		if num > sequence[len(sequence) - 1] {
			sequence = append(sequence, num)
		} else {
			var index int

			// pass the address of int to be written in this copy in place
			binarySearchLc(0, len(sequence) - 1, num, sequence, &index)
			sequence[index] = num

		}
	}

	return len(sequence)

}
