package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := ""
	for i := 0; i <= len(str); i++ {
		var char byte
		if i < len(str) {
			char = str[i]
		} else {
			char = ' ' // force final word processing
		}

		if char != ' ' {
			word += string(char)
		} else if word != "" {
			if _, exists := result[word]; exists {
				result[word]++
			} else {
				result[word] = 1
			}
			word = ""
		}
	}
	return result
}
