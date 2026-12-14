package binarySearch

func BinarySearch(left, right int, arr []int, key int) int {

	if left > right {
		return -1
	}

	mid := (left + right) / 2

	if arr[mid] == key {
		return mid

	} else if arr[mid] < key {
		return BinarySearch(mid+1, right, arr, key)
	}

	return BinarySearch(left, mid-1, arr, key)

}
