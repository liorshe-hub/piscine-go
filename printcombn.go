package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}

	// digit runes (avoid any rune() casts)
	digits := [...]rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}

	// start with [0,1,2,...,n-1]
	var a [10]int
	for i := 0; i < n; i++ {
		a[i] = i
	}

	for {
		// print current combination
		for i := 0; i < n; i++ {
			z01.PrintRune(digits[a[i]])
		}

		// find next combination position to increment
		i := n - 1
		for i >= 0 && a[i] == 10-n+i {
			i--
		}
		if i < 0 {
			break // last combo was printed
		}

		// separator for next output
		z01.PrintRune(',')
		z01.PrintRune(' ')

		// increment and reset the tail
		a[i]++
		for j := i + 1; j < n; j++ {
			a[j] = a[j-1] + 1
		}
	}

	z01.PrintRune('\n')
}
