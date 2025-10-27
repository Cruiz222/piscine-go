package piscine

func DescendAppendRange(max, min int) []int {
	if max <= min {
		return nil
	}

	size := max - min
	var result []int

	for i := 0; i < size; i++ {
		result = append(result, max-i)
	}

	return result
}
