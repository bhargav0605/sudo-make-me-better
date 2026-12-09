func groupAnagrams(strs []string) [][]string {
	answers := make([][]string, 0)
	grouped := make([]bool, len(strs))

	for i, firstString := range strs {
		if grouped[i] {
			continue
		}

		group := []string{firstString}
		grouped[i] = true

		for j:=i+1;j<len(strs);j++{
			if !grouped[j] && isAnagram(firstString, strs[j]) {
				group = append(group, strs[j])
				grouped[j] = true
			}
 		}

		answers = append(answers, group)
	}
	return answers
}
func isAnagram(str1, str2 string) bool {
	if len(str1) != len(str2) {
		return false
	}

	var seen [26]int
	for i := 0; i < len(str1); i++ {
		seen[str1[i]-'a']++
		seen[str2[i]-'a']--
	}

	for _, count := range seen {
		if count != 0 {
			return false
		}
	}

	return true
}