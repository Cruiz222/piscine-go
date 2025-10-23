package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)

	// Use byte array instead of string literal
	message := []byte{120, 32, 61, 32, 52, 50, 44, 32, 121, 32, 61, 32, 50, 49}

	for i := 0; i < 14; i++ {
		z01.PrintRune(rune(message[i]))
	}
	z01.PrintRune('\n')
}
