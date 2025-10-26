package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	// Player 1
	printString("Player 1: ")
	printNumber(deck[0])
	printString(", ")
	printNumber(deck[1])
	printString(", ")
	printNumber(deck[2])
	z01.PrintRune('\n')

	// Player 2
	printString("Player 2: ")
	printNumber(deck[3])
	printString(", ")
	printNumber(deck[4])
	printString(", ")
	printNumber(deck[5])
	z01.PrintRune('\n')

	// Player 3
	printString("Player 3: ")
	printNumber(deck[6])
	printString(", ")
	printNumber(deck[7])
	printString(", ")
	printNumber(deck[8])
	z01.PrintRune('\n')

	// Player 4
	printString("Player 4: ")
	printNumber(deck[9])
	printString(", ")
	printNumber(deck[10])
	printString(", ")
	printNumber(deck[11])
	z01.PrintRune('\n')
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printNumber(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	if n >= 10 {
		printNumber(n / 10)
	}
	z01.PrintRune(rune('0' + n%10))
}
