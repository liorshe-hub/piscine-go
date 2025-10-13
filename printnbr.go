package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// collect digits
	var digits [10]int
	i := 0
	for n > 0 {
		digits[i] = n % 10
		n = n / 10
		i++
	}

	// print digits in reverse
	for j := i - 1; j >= 0; j-- {
		d := digits[j]
		var r rune = '0' + rune(d) // define rune variable here
		z01.PrintRune(r)
	}
}
