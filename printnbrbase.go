package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(n int, base string) {
    if !isValidBase(base) {
        return
    }

    if n == 0 {
        z01.PrintRune(rune(base[0]))
        return
    }

    if n < 0 {
        z01.PrintRune('-')
        // special case: smallest int
        if n == -9223372036854775808 {
            // manually print its absolute value as a string in base 10
            for _, r := range "9223372036854775808" {
                z01.PrintRune(r)
            }
            return
        }
        n = -n
    }

    printInBase(n, base)
}

func printInBase(n int, base string) {
    baseLen := len(base)
    if n >= baseLen {
        printInBase(n/baseLen, base)
    }
    z01.PrintRune(rune(base[n%baseLen]))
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
