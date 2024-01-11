package piscine

func Atoi(s string) int {
	result, sign := 0, 1
	i := 0

	// Skip leading whitespace
	for i < len(s) && s[i] == ' ' {
		i++
	}

	// Check for sign
	if i < len(s) && s[i] == '+' {
		i++
	} else if i < len(s) && s[i] == '-' {
		sign = -1
		i++
	}

	// Parse digits
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0 // Invalid character
		}
		result = result*10 + int(s[i]-'0')
	}

	return result * sign
}
