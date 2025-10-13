package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for a := 0; a <= 98; a++ {
		for b := a + 1; b <= 99; b++ {
			// Convert digits safely to rune type using intermediate vars
			da1 := '0' + rune(a/10)
			da2 := '0' + rune(a%10)
			db1 := '0' + rune(b/10)
			db2 := '0' + rune(b%10)

			z01.PrintRune(da1)
			z01.PrintRune(da2)
			z01.PrintRune(' ')
			z01.PrintRune(db1)
			z01.PrintRune(db2)

			if !(a == 98 && b == 99) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
