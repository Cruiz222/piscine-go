package piscine

func AtoiBase(s string, base string) int {
	// Check if base is valid
	if !isValidBase(base) {
		return 0
	}

	// Check if string contains only valid base characters
	for _, char := range s {
		if !containsChar(base, char) {
			return 0
		}
	}

	baseLen := len(base)
	result := 0
	power := 1

	// Process the string from right to left
	for i := len(s) - 1; i >= 0; i-- {
		char := s[i]
		digitValue := getDigitValue(base, char)
		result += digitValue * power
		power *= baseLen
	}

	return result
}

func isValidBase(base string) bool {
	// Base must contain at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Check for duplicate characters and + or - characters
	seen := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		if seen[char] {
			return false
		}
		seen[char] = true
	}

	return true
}

func containsChar(base string, char rune) bool {
	for _, c := range base {
		if c == char {
			return true
		}
	}
	return false
}

func getDigitValue(base string, char byte) int {
	for i, c := range base {
		if byte(c) == char {
			return i
		}
	}
	return -1
}
