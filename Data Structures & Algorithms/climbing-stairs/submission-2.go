func climbStairs(n int) int {
	var dp = make([]int, n+1)
	dp[0] = 1
	dp[1] = 1

    for i := 2; i < n+1; i++ {
		dp[i]=dp[i-1] + dp[i-2]
	}
	
	return dp[n]
}


// func climbStairs(n int) int {
//     if n == 0 {
// 		return 1
// 	}
// 	if n < 0 { 
// 		return 0
// 	}
// 	if dp[n] != -1 {
// 		return dp[n]
// 	}
// 	dp[n]=climbStairs(n-1) + climbStairs(n-2)

// 	return dp[n]
// }

// var dp [46]int
// func init() {
// 	for i := range dp {
// 		dp[i] = -1
// 	}
// }
