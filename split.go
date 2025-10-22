package piscine

func Split(s, sep string) []string {
	var result []string
	part := ""
	i := 0
	for i < len(s) {
		if i+len(sep) <= len(s) && s[i:i+len(sep)] == sep {
			result = append(result, part)
			part = ""
			i += len(sep)
		} else {
			part += string(s[i])
			i++
		}
	}
	result = append(result, part)
	return result
}
