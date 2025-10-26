package piscine

func Rot14(s string) string {
	var result []rune

	for _, c := range s {
		if c >= 'a' && c <= 'z' {
			// For lowercase letters, rotate by 14
			if c+14 > 'z' {
				c = c - 12 // Loop back to the beginning of the alphabet
			} else {
				c = c + 14
			}
		} else if c >= 'A' && c <= 'Z' {
			// For uppercase letters, rotate by 14
			if c+14 > 'Z' {
				c = c - 12 // Loop back to the beginning of the uppercase alphabet
			} else {
				c = c + 14
			}
		}
		// Add the transformed rune to the result slice
		result = append(result, c)
	}

	// Convert the result rune slice to a string and return
	return string(result)
}
