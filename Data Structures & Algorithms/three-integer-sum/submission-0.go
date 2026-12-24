func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	var res [][]int
	curr := 0
	for curr < len(nums)-2 && nums[curr] <= 0  {
		if curr > 0 && nums[curr] == nums[curr-1] {
    		curr++
    		continue
		}
		left, right := curr+1, len(nums)-1
		target := -nums[curr]
		for left < right {
			sum := nums[left] + nums[right]
			switch {
			case sum == target:
				res = append(res, []int{nums[left], nums[right], nums[curr]})
				left++
				right--
				for left < right && nums[left] == nums[left-1] {
                    left++
                }
                for left < right && nums[right] == nums[right+1] {
                    right--
                }
			case sum > target:
				right--
			default:
				left++
			}
		}
		curr++
	}

	return res
}
