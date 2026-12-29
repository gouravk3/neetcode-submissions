func isValid(s string) bool {
	if len(s) <= 1 {
		return false
	}
    m := map[byte]byte{
		'}': '{',
		')': '(',
		']': '[',
	}

	var st []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '(' || s[i] == '[' || s[i] == '{' {
			st = append(st, s[i])
		} else {
			if len(st) == 0 {
    			return false
			}
			v := m[s[i]]
			top := st[len(st)-1]
			if top != v {
				return false
			}
			st = st[:len(st)-1]
		}
	}

	return len(st) == 0
}
