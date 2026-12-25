func minEatingSpeed(piles []int, h int) int {
	low, high := 1, slices.Max(piles)
	res := high + 1
	for low <= high {
		mid := low + (high - low)/2

		if helper(piles, h, mid) {
			res = mid
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return res
}

// func helper(piles []int, h, rate int) bool {
// 	curr, extra := 0, 0

// 	for curr < len(piles) { 
// 		if h == 0 {
// 			return false
// 		}
// 		if extra > 0 {
// 			if extra > rate {
// 				extra -= rate
// 				h--
// 			} else {
// 				extra = 0
// 				h--
// 				curr++
// 			}
// 		} else if piles[curr] > rate {
// 			extra = piles[curr] - rate
// 			h--
// 		} else if piles[curr] <= rate {
// 			h--
// 			curr++
// 		}
// 	}
// 	return true
// }

func helper(piles []int, h, rate int) bool {
    for _, pile := range piles {
        h -= (pile + rate - 1) / rate

        if h < 0 {
            return false
        }
    }

    return true
}