package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)

	item := ""
	for _, char := range str {
		if char == ' ' {
			if item != "" {
				summary[item]++
				item = ""
			}
		} else {
			item += string(char)
		}
	}

	if item != "" {
		summary[item]++
	}

	return summary
}
