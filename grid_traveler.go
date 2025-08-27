package main

import "fmt"

// time complexity is O(2^(m+n))
// space complexity is O(m+n)
// this is very slow for 18 x 18!
func gridTravelerRecursive(m, n int) int {
	if m == 0 || n == 0 {
		return 0
	}
	if m == 1 && n == 1 {
		return 1
	}

	return gridTravelerRecursive(m-1, n) + gridTravelerRecursive(m, n-1)
}

// time complexity is O(m*n)
// space complexity is O(m+n)
// this is very fast for 18 x 18!
func gridTravelerMemoization(m, n int, memo map[string]int) int {
	if m == 0 || n == 0 {
		return 0
	}
	if m == 1 && n == 1 {
		return 1
	}

	key := fmt.Sprintf("%d_%d", m, n)
	if v, ok := memo[key]; ok {
		return v
	}

	memo[key] = gridTravelerMemoization(m-1, n, memo) + gridTravelerMemoization(m, n-1, memo)
	return memo[key]
}

// time complexity is O(m*n)
// space complexity is O(m*n)
func gridTravelerTabulation(m, n int) int {
	if m == 0 || n == 0 {
		return 0
	}
	if m == 1 && n == 1 {
		return 1
	}

	// keep index shifted by 1
	dp := make([][]int, m)
	for i := range dp {
		dp[i] = make([]int, n)
	}

	for i := range m {
		dp[i][0] = 1
	}
	for j := range n {
		dp[0][j] = 1
	}

	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			dp[i][j] = dp[i-1][j] + dp[i][j-1]
		}
	}

	return dp[m-1][n-1]
}
