package piscine

func IsPrime(nb int) bool {
	if nb > 1 {
		prime := 0
		for i := 2; i <= nb; i++ {
			if nb%i == 0 {
				prime += 1
				if prime > 1 {
					return false
				}
			}
		}
		if prime == 1 {
			return true
		}
	}
	return false
}
