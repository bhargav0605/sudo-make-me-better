func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	used := make([]bool, len(t))

	for i:=0;i<len(s);i++ {
		matched := false

		for j:=0;j<len(t);j++{
			if !used[j] && s[i] == t[j] {
				used[j] = true
				matched = true
				break
			} 
		}

		if !matched {
			return false
		}
	}
	return true
}
