package main

// time complexity is O(2^n)
// space complexity is O(n)
// try running for n=50, it takes a hell amount of time!
func fibRecursion(n int) int {
	if n == 0 || n == 1 {
		return n
	}

	return fibRecursion(n-1) + fibRecursion(n-2)
}

// time complexity is O(n)
// space complexity is O(n)
// try running for n=50, and it is so fast!
func fibMemoization(n int, memo map[int]int) int {
	if n == 0 || n == 1 {
		return n
	}

	if v, ok := memo[n]; ok {
		return v
	}

	memo[n] = fibMemoization(n-1, memo) + fibMemoization(n-2, memo)
	return memo[n]
}

// time complexity is O(n)
// space complexity is O(n)
func fibTabulation(n int) int {
	if n == 0 || n == 1 {
		return n
	}

	dp := make([]int, n+1)
	dp[0] = 0
	dp[1] = 1

	for i := 2; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2]
	}

	return dp[n]
}

// time complexity is O(n)
// space complexity is O(1)
func fibOptimizedDP(n int) int {
	if n == 0 || n == 1 {
		return n
	}

	first, second := 0, 1

	for i := 2; i <= n; i++ {
		third := first + second
		first = second
		second = third
	}

	return second
}
