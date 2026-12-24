func isPalindrome(s string) bool {
	left, right := 0, len(s)-1
	for left < right {
		if !isAplhaNumeric(s[left]) {
			left++
			continue
		}
		if !isAplhaNumeric(s[right]) {
			right--
			continue
		}

		if !compare(s[left], s[right]) {return false}
		left++
		right--
	}

	return true
}

func isAplhaNumeric(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

func compare(b1, b2 byte) bool {
	if b1 >= 'A' && b1 <= 'Z' {
		b1 += 'a' - 'A'
	}

	if b2 >= 'A' && b2 <= 'Z' {
		b2 += 'a' - 'A'
	}

	return b1 == b2
}

// ab c d dcba
