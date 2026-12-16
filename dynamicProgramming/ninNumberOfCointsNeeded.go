package dynamicProgramming

import "math"

func getMinCoins(currIndex, amount int, coins []int, cache map[[2]int]int) int {

	if currIndex == len(coins) && amount == 0 {
		return 0
	}

	if currIndex == len(coins) {
		return math.MaxInt
	}

	if amount - coins[currIndex] < 0 {
		return getMinCoins(currIndex + 1, amount, coins, cache)
	}

	key := [2]int{currIndex, amount}
	if value, exists := cache[key]; exists {
		return value
	}


	op1 := getMinCoins(currIndex, amount - coins[currIndex], coins, cache)
	op2 := getMinCoins(currIndex + 1, amount, coins, cache)

	if op1 != math.MaxInt {
		op1++
	}


	cache[key] = min(op1, op2)
	return cache[key]

}

func MinCoins(coins []int, amount int) int {

	cache := make(map[[2]int]int)

	minCoinsNeeded := getMinCoins(0, amount, coins, cache)
	if minCoinsNeeded == math.MaxInt {
		return -1
	}

	return minCoinsNeeded

}