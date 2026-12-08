func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	var counter [26]int
	for i:=0;i<len(s);i++{
		indexOfS := s[i] - 'a'
		indexOfT := t[i] - 'a'

		counter[indexOfS]++
		counter[indexOfT]--
	}

	for i:=0;i<len(counter);i++{
		if counter[i] != 0{
			return false
		}
	}
	return true

}
