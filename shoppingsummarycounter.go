package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	itemCount := make(map[string]int)
	items := split(str, " ")

	for _, item := range items {
		if item != "" {
			itemCount[item]++
		}
	}

	return itemCount
}

func split(str string, delimiter string) []string {
	var result []string
	start := 0
	for i := 0; i < len(str); i++ {
		if str[i:i+1] == delimiter {
			if i > start {
				result = append(result, str[start:i])
			}
			start = i + 1
		}
	}
	if len(str) > start {
		result = append(result, str[start:])
	}
	return result
}
