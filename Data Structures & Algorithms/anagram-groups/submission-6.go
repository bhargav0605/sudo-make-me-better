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
