package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(n int, base string) {
	if !isValidBase(base) {
		return
	}

	// Zero prints the first digit of the base.
	if n == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// Print sign for negative numbers, but convert the algorithm
	// to work entirely with a *negative* n to avoid MinInt overflow.
	if n < 0 {
		z01.PrintRune('-')
		printNegInBase(n, base) // n is already negative
	} else {
		printNegInBase(-n, base) // make it negative safely
	}
}

// Works with n <= 0 to avoid overflow on -MinInt.
// Prints recursively: higher digits first, then the last digit.
func printNegInBase(n int, base string) {
	baseLen := len(base)
	if n <= -baseLen {
		printNegInBase(n/baseLen, base)
	}
	// Since n is negative, n % baseLen is <= 0 in Go.
	// Negate it to get a positive index into base.
	digit := -(n % baseLen)
	z01.PrintRune(rune(base[digit]))
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i, c := range base {
		if c == '+' || c == '-' {
			return false
		}
		for j, d := range base {
			if i != j && c == d {
				return false
			}
		}
	}
	return true
}
