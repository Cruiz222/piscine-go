package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Check if base is valid
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	// Handle the special case of 0
	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// Handle negative numbers
	if nbr < 0 {
		z01.PrintRune('-')
		// Handle the edge case of the smallest negative number
		if nbr == -9223372036854775808 {
			// Special handling for min int64 value
			baseLen := len(base)
			nbr = -(nbr + 1) // Make positive but adjust for overflow
			printBaseRecursive(nbr/baseLen, base, baseLen)
			lastDigit := nbr % baseLen
			z01.PrintRune(rune(base[lastDigit+1])) // Adjust for the +1 we did earlier
			return
		}
		nbr = -nbr
	}

	printBaseRecursive(nbr, base, len(base))
}

func isValidBase(base string) bool {
	// Base must contain at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Check for duplicate characters and + or - characters
	seen := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		if seen[char] {
			return false
		}
		seen[char] = true
	}

	return true
}

func printBaseRecursive(nbr int, base string, baseLen int) {
	if nbr > 0 {
		printBaseRecursive(nbr/baseLen, base, baseLen)
		z01.PrintRune(rune(base[nbr%baseLen]))
	}
}
