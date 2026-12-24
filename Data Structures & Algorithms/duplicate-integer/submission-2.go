func hasDuplicate(nums []int) bool {
	if len(nums) == 0 {
		return false
	}
    slices.Sort(nums)
	curr := nums[0]
	for i := 1; i < len(nums); i++ {
		if curr == nums[i] {
			return true
		} else {
			curr = nums[i]
		}
	}

	return false
}
