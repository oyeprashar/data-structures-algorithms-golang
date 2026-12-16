package dynamicProgramming

func isTargetSumPossible(currIndex int, arr []int, target int, cache map[[2]int]bool) bool {

	if target == 0 {
		return true
	}

	if currIndex == len(arr) {
		return false
	}

	key := [2]int{currIndex, target}
	if value, exists := cache[key]; exists{
		return value
	}

	op1 := isTargetSumPossible(currIndex+1, arr, target-arr[currIndex], cache)
	op2 := isTargetSumPossible(currIndex+1, arr, target, cache)

	cache[key] =  op1 || op2
	return cache[key]

}

func IsEqualSumPartitionPossible(arr []int) bool {

	totalSum := 0
	for i := range len(arr) {
		totalSum += arr[i]
	}


	if totalSum%2 == 1 {
		return false
	}

	target := totalSum / 2

	cache := make(map[[2]int]bool)

	return isTargetSumPossible(0, arr, target, cache)

}
