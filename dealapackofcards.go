package piscine

func DealAPackOfCards(deck []int) {
	// Player 1
	writeString("Player 1: ")
	writeNumber(deck[0])
	writeString(", ")
	writeNumber(deck[1])
	writeString(", ")
	writeNumber(deck[2])
	writeString("\n")

	// Player 2
	writeString("Player 2: ")
	writeNumber(deck[3])
	writeString(", ")
	writeNumber(deck[4])
	writeString(", ")
	writeNumber(deck[5])
	writeString("\n")

	// Player 3
	writeString("Player 3: ")
	writeNumber(deck[6])
	writeString(", ")
	writeNumber(deck[7])
	writeString(", ")
	writeNumber(deck[8])
	writeString("\n")

	// Player 4
	writeString("Player 4: ")
	writeNumber(deck[9])
	writeString(", ")
	writeNumber(deck[10])
	writeString(", ")
	writeNumber(deck[11])
	writeString("\n")
}

func writeNumber(n int) {
	if n < 0 {
		writeByte('-')
		n = -n
	}

	if n >= 10 {
		writeNumber(n / 10)
	}
	writeByte(byte('0' + n%10))
}

func writeString(s string) {
	for i := 0; i < len(s); i++ {
		writeByte(s[i])
	}
}

//go:linkname writeByte runtime.writeByte
func writeByte(b byte)
