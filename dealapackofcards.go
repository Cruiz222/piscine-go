package piscine

func DealAPackOfCards(deck []int) {
	cardsPerPlayer := 3
	for i := 0; i < 4; i++ {
		start := i * cardsPerPlayer
		print("Player ", i+1, ": ", deck[start], ", ", deck[start+1], ", ", deck[start+2], "\n")
	}
}
