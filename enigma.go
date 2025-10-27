package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// Store original values
	tempA := ***a
	tempB := *b
	tempC := *******c
	tempD := ****d

	// Perform the swaps according to the specification
	***a = tempB     // b into a
	*b = tempD       // d into b
	*******c = tempA // a into c
	****d = tempC    // c into d
}
