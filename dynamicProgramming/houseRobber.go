package dynamicProgramming

func robHouses(currIndex int, nums []int, cache map[int]int) int {

	if currIndex >= len(nums) {
		return 0
	}

	if value, exists := cache[currIndex]; exists {
		return value
	}

	op1 := nums[currIndex] + robHouses(currIndex+2, nums, cache)
	op2 := robHouses(currIndex+1, nums, cache)

	cache[currIndex] = max(op1, op2)
	return cache[currIndex]
}

func rob(nums []int) int {

	cache := make(map[int]int)
	return robHouses(0, nums, cache)

}
