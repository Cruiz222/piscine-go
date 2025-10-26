package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)

	start := -1
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			if start == -1 {
				start = i
			}
		} else {
			if start != -1 {
				item := str[start:i]
				summary[item]++
				start = -1
			}
		}
	}

	if start != -1 {
		item := str[start:]
		summary[item]++
	}

	return summary
}
