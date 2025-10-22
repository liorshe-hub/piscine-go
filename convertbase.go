package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	fromLen := len(baseFrom)
	toLen := len(baseTo)
	n := 0
	for _, ch := range nbr {
		for i, b := range baseFrom {
			if ch == b {
				n = n*fromLen + i
				break
			}
		}
	}
	if n == 0 {
		return string(baseTo[0])
	}
	result := ""
	for n > 0 {
		result = string(baseTo[n%toLen]) + result
		n /= toLen
	}
	return result
}
