func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	for _, num := range nums {
		freq[num]++
	}

	buckets := make([][]int, len(nums)+1)
	for k, v := range freq {
		buckets[v] = append(buckets[v], k)
	}

	res := make([]int, 0, k)
	for i := len(buckets)-1; i >= 1 && len(res) < k; i-- {
		for _, num := range buckets[i] {
			res = append(res, num)
			if len(res) == k {return res}
		}
	}

	return res
}


// func topKFrequent(nums []int, k int) []int {
// 	freq := make(map[int]int)

// 	for _, num := range nums {
// 		freq[num]++
// 	}

// 	keys := slices.Collect(maps.Keys(freq))

// 	slices.SortFunc(keys, func(a,b int) int{
// 		return cmp.Compare(freq[b], freq[a])
// 	})

// 	return keys[:k]
// }
