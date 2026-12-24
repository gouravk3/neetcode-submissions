func maxProfit(prices []int) int {
	if len(prices) < 2 {
		return 0
	}
	left, right := 0, 1
	res := 0 
	for right < len(prices) {
		res = max(res, prices[right] - prices[left])
		if prices[left] > prices[right] {
			left = right
		}
		
		right++
	}

	return res
}
