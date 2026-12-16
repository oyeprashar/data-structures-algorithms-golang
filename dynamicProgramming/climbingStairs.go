package dynamicProgramming

func countWays(n int, cache map[int]int) int {

	if n == 0 {
		return 1
	}

	if n < 0 {
		return 0
	}

	if value, ok := cache[n]; ok {
		return value
	}

	op1 := countWays(n-1, cache)
	op2 := countWays(n-2, cache)

	cache[n] = op1 + op2
	return cache[n]

}

func climbStairs(n int) int {

	cache := make(map[int]int)
	return countWays(n, cache)

}
