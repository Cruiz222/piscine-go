package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	// Iterate over the first number from 99 down to 01
	for i := 99; i >= 1; i-- {
		// Iterate over the second number from i-1 down to 00
		for j := i - 1; j >= 0; j-- {
			// Print the first number as two digits
			z01.PrintRune(rune('0' + i/10)) // Tens place of i
			z01.PrintRune(rune('0' + i%10)) // Ones place of i

			// Print a space between the numbers
			z01.PrintRune(' ')

			// Print the second number as two digits
			z01.PrintRune(rune('0' + j/10)) // Tens place of j
			z01.PrintRune(rune('0' + j%10)) // Ones place of j

			// Add a comma and space after each pair, except for the last pair
			if !(i == 1 && j == 0) {
				z01.PrintRune(',') // Print comma
				z01.PrintRune(' ') // Print space
			}
		}
	}
}
