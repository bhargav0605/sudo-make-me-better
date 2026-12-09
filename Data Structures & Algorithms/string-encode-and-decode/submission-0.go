type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var encoded strings.Builder

	for _, word := range strs {
		encoded.WriteString(strconv.Itoa(len(word)))
		encoded.WriteByte('#')
		encoded.WriteString(word)
	}

	return encoded.String()
}

func (s *Solution) Decode(encoded string) []string {
	decoded := make([]string, 0)
	for i:=0;i<len(encoded); {
		length := 0
		for encoded[i] != '#' {
			length = length*10 + int(encoded[i]-'0')
			i++
		}

		i++
		end := i+length
		decoded = append(decoded, encoded[i:end])
		i = end


	}
	return decoded

}
