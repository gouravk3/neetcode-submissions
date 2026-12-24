func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)

	for _, num := range nums {
		freq[num]++
	}

	keys := slices.Collect(maps.Keys(freq))

	slices.SortFunc(keys, func(a,b int) int{
		return cmp.Compare(freq[b], freq[a])
	})


	return keys[:k]
}
