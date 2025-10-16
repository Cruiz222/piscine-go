package piscine

func FindNextPrime(nb int) int {
	// Handle numbers less than 2
	if nb < 2 {
		return 2
	}

	// Start from the given number and check upwards
	for i := nb; ; i++ {
		if IsPrime(i) {
			return i
		}
	}
}

// Optimized prime check from previous exercise
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}
