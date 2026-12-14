package binarySearch

func binarySearchFirstOccurrence(left, right int, nums, res []int, target int) []int {

	if left > right {
		return res
	}

	mid := (left + right) / 2

	if nums[mid] == target {
		res[0] = mid
		return binarySearchFirstOccurrence(left, mid-1, nums, res, target)
	}

	if nums[mid] < target {
		return binarySearchFirstOccurrence(mid+1, right, nums, res, target)
	} else {
		return binarySearchFirstOccurrence(left, mid-1, nums, res, target)
	}

}

func binarySearchLastOccurrence(left, right int, nums, res []int, target int) []int {

	if left > right {
		return res
	}

	mid := (left + right) / 2

	if nums[mid] == target {
		res[1] = mid
		return binarySearchLastOccurrence(mid+1, right, nums, res, target)
	}

	if nums[mid] < target {
		return binarySearchLastOccurrence(mid+1, right, nums, res, target)
	} else {
		return binarySearchLastOccurrence(left, mid-1, nums, res, target)
	}

}

func searchRange(nums []int, target int) []int {

	res := []int{-1, -1}
	binarySearchFirstOccurrence(0, len(nums)-1, nums, res, target)
	binarySearchLastOccurrence(0, len(nums)-1, nums, res, target)

	return res

}
