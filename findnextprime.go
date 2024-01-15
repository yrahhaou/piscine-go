package piscine

func FindNextPrime(nb int) int {
	if nb > 1 {
		prime := 0
		if nb == 2 {
			return 2
		}
		for i := 2; i <= nb; i++ {
			if nb%2 != 0 {
				if nb%i == 0 {
					prime += 1
					if prime > 1 {
						prime = 0
						i = 2
						nb += 2
					}
				}
			} else {
				nb++
			}
		}
		return nb
	}
	return 2
}
