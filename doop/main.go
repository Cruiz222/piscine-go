package main

import "os"

func main() {
	// Check for exactly 3 arguments
	if len(os.Args) != 4 {
		return
	}

	// Parse first number
	a, ok := Atoi(os.Args[1])
	if !ok {
		return
	}

	// Parse operator
	operator := os.Args[2]
	if operator != "+" && operator != "-" && operator != "*" && operator != "/" && operator != "%" {
		return
	}

	// Parse second number
	b, ok := Atoi(os.Args[3])
	if !ok {
		return
	}

	// Perform operation based on operator
	switch operator {
	case "+":
		result, overflow := add64(a, b)
		if overflow {
			return
		}
		PrintNumber(result)
	case "-":
		result, overflow := sub64(a, b)
		if overflow {
			return
		}
		PrintNumber(result)
	case "*":
		result, overflow := mul64(a, b)
		if overflow {
			return
		}
		PrintNumber(result)
	case "/":
		if b == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		result, overflow := div64(a, b)
		if overflow {
			return
		}
		PrintNumber(result)
	case "%":
		if b == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		result := a % b
		PrintNumber(result)
	}
}

// Atoi converts string to int64 with overflow checking
func Atoi(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}

	var result int64
	var sign int64 = 1
	i := 0

	// Handle sign
	if s[0] == '+' {
		i++
	} else if s[0] == '-' {
		sign = -1
		i++
	}

	// Convert digits
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}

		digit := int64(s[i] - '0')

		// Check for overflow before multiplying
		if result > (1<<63-1-digit)/10 {
			return 0, false
		}

		result = result*10 + digit
	}

	result *= sign

	// Check bounds for int64
	if result < (-1<<63) || result > (1<<63-1) {
		return 0, false
	}

	return result, true
}

// PrintNumber prints an int64 number without using fmt
func PrintNumber(n int64) {
	if n == 0 {
		os.Stdout.WriteString("0\n")
		return
	}

	// Handle negative numbers
	if n < 0 {
		os.Stdout.WriteString("-")
		n = -n
	}

	// Convert number to string in reverse order
	var digits []byte
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}

	// Print digits in correct order (reverse of what we collected)
	for i := len(digits) - 1; i >= 0; i-- {
		os.Stdout.Write([]byte{digits[i]})
	}
	os.Stdout.WriteString("\n")
}

// Safe addition with overflow checking
func add64(a, b int64) (int64, bool) {
	if b > 0 {
		if a > (1<<63 - 1 - b) {
			return 0, true // overflow
		}
	} else if b < 0 {
		if a < (-1<<63 - b) {
			return 0, true // underflow
		}
	}
	return a + b, false
}

// Safe subtraction with overflow checking
func sub64(a, b int64) (int64, bool) {
	if b < 0 {
		if a > (1<<63 - 1 + b) {
			return 0, true // overflow
		}
	} else if b > 0 {
		if a < (-1<<63 + b) {
			return 0, true // underflow
		}
	}
	return a - b, false
}

// Safe multiplication with overflow checking
func mul64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, false
	}

	result := a * b
	if a == -1<<63 && b == -1 {
		return 0, true // Special case: min * -1 overflows
	}
	if b != 0 && result/b != a {
		return 0, true // Overflow detected
	}
	return result, false
}

// Safe division with overflow checking
func div64(a, b int64) (int64, bool) {
	if a == -1<<63 && b == -1 {
		return 0, true // Special case: min / -1 overflows
	}
	return a / b, false
}
