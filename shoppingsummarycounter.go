package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)

	// Split the string into words manually
	words := []string{}
	currentWord := ""

	for _, char := range str {
		if char == ' ' {
			if currentWord != "" {
				words = append(words, currentWord)
				currentWord = ""
			}
		} else {
			currentWord += string(char)
		}
	}

	// Don't forget the last word
	if currentWord != "" {
		words = append(words, currentWord)
	}

	// Count each word
	for _, word := range words {
		summary[word]++
	}

	return summary
}
