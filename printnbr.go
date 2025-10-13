package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	// Special case
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Print sign (but DON'T negate yet; MinInt would overflow)
	if n < 0 {
		z01.PrintRune('-')
	}

	// Collect absolute digits into a buffer (supports 64-bit ints easily)
	var buf [32]int
	i := 0
	x := n
	for x != 0 {
		d := x % 10       // may be negative
		if d < 0 {        // make it positive without overflow
			d = -d
		}
		buf[i] = d
		i++
		x = x / 10
	}

	// Digits as runes (avoids rune() casts entirely)
	digitRune := [...]rune{'0','1','2','3','4','5','6','7','8','9'}

	// Print in reverse (most significant first)
	for j := i - 1; j >= 0; j-- {
		z01.PrintRune(digitRune[buf[j]])
	}
}
