func isPalindrome(s string) bool {
	var letters []string

	for _, r := range s {
		if r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			letters = append(letters, string(unicode.ToLower(r)))
		}
	}
	start := 0
	end := len(letters)-1

	for start < end {
		if letters[start] != letters[end] {
			return false
		}
		start++
		end--
	}
	return true
}
