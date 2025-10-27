package piscine

func PodiumPosition(podium [][]string) [][]string {
	length := len(podium)
	corrected := make([][]string, length)

	for i := 0; i < length; i++ {
		corrected[i] = podium[length-1-i]
	}

	return corrected
}
