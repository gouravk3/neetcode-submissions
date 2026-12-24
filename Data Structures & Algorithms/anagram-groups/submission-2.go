func groupAnagrams(strs []string) [][]string {
    m := make(map[[26]int][]string)

    for i := 0; i < len(strs); i++ {
        freq := strFreq(strs[i])
        m[freq] = append(m[freq], strs[i])
    }

    var res [][]string
    for _, v := range m {
        res = append(res, v)
    }

    return res
}

func strFreq(str string) [26]int {
    res := [26]int{}
    for i := 0; i < len(str); i++ {
        res[str[i]-'a']++
    }

    return res
}

// func groupAnagrams(strs []string) [][]string {
// 	var res [][]string
// 	m := make(map[string][]string)
// 	visited := make([]bool, len(strs))

// 	for i := 0; i < len(strs); i++ {
// 		if !visited[i] {
// 			m[strs[i]] = append(m[strs[i]], strs[i])
// 		}
// 		for j := i + 1; j < len(strs); j++ {
// 			if checkAnagram(strs[i], strs[j]) && !visited[j] {
// 				m[strs[i]] = append(m[strs[i]], strs[j])
// 				visited[j] = true
// 			}
// 		}
// 	}

// 	for _, v := range m {
// 		res = append(res, v)
// 	}
// 	return res
// }

// func checkAnagram(s string, t string) bool {
// 	if len(s) != len(t) {return false}
//     freq := [26]int{}

// 	for i := 0; i < len(s); i++ {
// 		freq[s[i]-'a']++
//         freq[t[i]-'a']--
// 	}

//     for _, count := range freq {
//         if count > 0 {
//             return false
//         }
//     }

// 	return true
// }
