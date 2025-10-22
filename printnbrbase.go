package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		if nbr == -9223372036854775808 {
			PrintNbrBase(-(nbr / len(base)), base)
			z01.PrintRune(rune(base[-(nbr % len(base))]))
			return
		}
		nbr = -nbr
	}

	baseLen := len(base)
	var result []rune
	for nbr > 0 {
		result = append([]rune{rune(base[nbr%baseLen])}, result...)
		nbr /= baseLen
	}

	for _, r := range result {
		z01.PrintRune(r)
	}
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}
