package piscine

import "github.com/01-edu/z01"

func ForEach(f func(int), a []int) {
	for _, value := range a {
		f(value)
	}
}

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n >= 10 {
		PrintNbr(n / 10)
	}
	z01.PrintRune(rune('0' + n%10))
}

func main() {
	a := []int{1, 2, 3, 4, 5, 6}
	ForEach(PrintNbr, a)
	z01.PrintRune('\n')
}
