package piscine

func Unmatch(a []int) int {
	// Create a copy to sort
	arr := make([]int, len(a))
	copy(arr, a)

	// Simple bubble sort
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}

	// Check for pairs in sorted array
	for i := 0; i < len(arr); i += 2 {
		// If we're at the last element, it's unmatched
		if i == len(arr)-1 {
			return arr[i]
		}
		// If current doesn't match next, it's unmatched
		if arr[i] != arr[i+1] {
			return arr[i]
		}
	}

	return -1
}
