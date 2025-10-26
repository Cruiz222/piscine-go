package piscine

func DealAPackOfCards(deck []int) {
	cardsPerPlayer := 3
	result := ""
	for i := 0; i < 4; i++ {
		start := i * cardsPerPlayer
		if i > 0 {
			result += "\n"
		}
		result += "Player " + itoa(i+1) + ": " + itoa(deck[start]) + ", " + itoa(deck[start+1]) + ", " + itoa(deck[start+2])
	}
	output(result)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := false
	if n < 0 {
		negative = true
		n = -n
	}

	digits := []byte{}
	for n > 0 {
		digit := n % 10
		digits = append([]byte{byte('0' + digit)}, digits...)
		n /= 10
	}

	if negative {
		digits = append([]byte{'-'}, digits...)
	}

	return string(digits)
}

func output(s string) {
	for i := 0; i < len(s); i++ {
		writeByte(s[i])
	}
}

func writeByte(byte)
