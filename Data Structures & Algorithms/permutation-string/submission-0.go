func checkInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {return false}

	s1Freq := freq(s1)
	left, right := 0, len(s1)-1

	for right < len(s2) {
		if s1Freq == freq(s2[left:right+1]) {return true}
		left++
		right++
	}

	return false
}

func freq(s string) [26]int {
	var freqStore [26]int

	for i := 0; i < len(s); i++ {
		freqStore[s[i] -  'a']++
	}

	return freqStore
}