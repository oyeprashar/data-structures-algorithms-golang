package binarySearch

func getPivotIndex(left, right int, arr []int) int {

	if left > right {
		return -1
	}

	mid := (left + right) / 2

	// logic to return the pivot index
	if mid != 0 && arr[mid] < arr[mid-1] {
		return mid

	} else if mid != len(arr)-1 && arr[mid] > arr[mid+1] {
		return mid + 1

	}

	// logic to travese the array
	if arr[mid] > arr[left] {
		return getPivotIndex(mid+1, right, arr)
	} else {
		return getPivotIndex(left, mid-1, arr)
	}

}

func searchPivotIndex(nums []int, target int) int {
	return getPivotIndex(0, len(nums)-1, nums)
}
