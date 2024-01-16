package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	} else if nb == 3 {
		return 3
	} else if nb <= 5 {
		return 5
	} else if nb%2 == 0 {
		nb++
	}
	for {
		is_prime := true
		for i := 3; i*i <= nb; i += 2 {
			if nb%i == 0 {
				is_prime = false
				nb += 2
				break
			}
		}
		if is_prime {
			return nb
		}
	}
}
