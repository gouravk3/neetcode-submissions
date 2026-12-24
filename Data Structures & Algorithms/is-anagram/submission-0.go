func isAnagram(s string, t string) bool {
	if len(s) != len(t) {return false}
	bs := []byte(s)
	bt := []byte(t)

	slices.Sort(bs)
	slices.Sort(bt)

	for i := range len(bs) {
		if bs[i] != bt[i] {return false}
	}

	return true
}
