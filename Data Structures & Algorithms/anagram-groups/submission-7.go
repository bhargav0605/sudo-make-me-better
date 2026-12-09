func groupAnagrams(strs []string) [][]string {
	groups :=make(map[[26]int][]string)

	for _, word := range strs {
		var counts [26]int

		for i:=0;i<len(word);i++{
			letterIndex := word[i] - 'a'
			counts[letterIndex]++
		}

		groups[counts] = append(groups[counts], word)
	}

	answers := make([][]string, 0, len(groups))

	for _, group :=range groups {
		answers = append(answers, group)
	}
	return answers
}

/**
Time is expected \(O(n + L)\). Space is \(O(n)\) including the result.
- \(n\) is the number of words. Each word does one map lookup and append.
- \(L\) is the total number of letters across all words. The inner loop visits each letter once.
For space, the returned groups hold \(n\) string entries. If the interviewer excludes the result, the map uses \(O(g)\) extra space for \(g\) distinct groups. Since \(g \le n\), that’s \(O(n)\) in the worst case. Each letter-count array has a fixed size of 26.

If the interviewer gives you a maximum word length \(k \ge 1\), you can also state the expected time as \(O(nk)\), since \(L \le nk\).
*/

