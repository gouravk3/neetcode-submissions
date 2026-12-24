func lengthOfLongestSubstring(s string) int {
	left, maxLen := 0, 0
	m := make(map[byte]int)

	for right := 0; right < len(s); right++ {
		if idx, ok := m[s[right]]; ok {
			m[s[right]] = right
			left = max(left, idx+1)
		}
		m[s[right]] = right
		maxLen = max(maxLen, right-left+1)
	}

	return maxLen
}
