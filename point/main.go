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

	var c rune
	c = 120
	z01.PrintRune(c)
	c = 32
	z01.PrintRune(c)
	c = 61
	z01.PrintRune(c)
	c = 32
	z01.PrintRune(c)
	c = 52
	z01.PrintRune(c)
	c = 50
	z01.PrintRune(c)
	c = 44
	z01.PrintRune(c)
	c = 32
	z01.PrintRune(c)
	c = 121
	z01.PrintRune(c)
	c = 32
	z01.PrintRune(c)
	c = 61
	z01.PrintRune(c)
	c = 32
	z01.PrintRune(c)
	c = 50
	z01.PrintRune(c)
	c = 49
	z01.PrintRune(c)
	c = 10
	z01.PrintRune(c)
}
