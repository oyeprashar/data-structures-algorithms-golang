package binarySearch

import "math"

func binarySearch(left, right int, res []int, target int) int {

	if left > right {
		return -1
	}

	mid := int(math.Ceil((float64(left) + float64(right)) / 2))

	if mid*mid <= target {
		// save and minimise
		res[0] = mid
		return binarySearch(mid+1, right, res, target)
	}

	return binarySearch(left, mid-1, res, target)
}

func mySqrt(x int) int {

	res := []int{-1}
	binarySearch(0, x, res, x)
	return res[0]

}
