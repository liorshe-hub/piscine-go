ppackage piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for a := 0; a <= 98; a++ {
		for b := a + 1; b <= 99; b++ {
			// Print the two digits of 'a'
			z01.PrintRune('0' + a/10)
			z01.PrintRune('0' + a%10)
			z01.PrintRune(' ')
			// Print the two digits of 'b'
			z01.PrintRune('0' + b/10)
			z01.PrintRune('0' + b%10)

			if !(a == 98 && b == 99) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
