package dynamicProgramming

func knapsack01Helper(currIndex int, capacity int, values, weights []int, cache map[[2]int]int) int {

	if capacity == 0 || currIndex == len(values) {
		return 0
	}

	if capacity-weights[currIndex] < 0 {
		return knapsack01Helper(currIndex+1, capacity, values, weights, cache)
	}

	key := [2]int{currIndex, capacity}
	if value, exists := cache[key]; exists{
		return value
	}

	op1 := values[currIndex] + knapsack01Helper(currIndex+1, capacity-weights[currIndex], values, weights, cache)
	op2 := knapsack01Helper(currIndex+1, capacity, values, weights, cache)

	cache[key] = max(op1, op2)
	return cache[key]

}

func Knapsack01(capacity int, values, weights []int) int {

	cache := make(map[[2]int]int)
	return knapsack01Helper(0, capacity, values, weights, cache)

}
