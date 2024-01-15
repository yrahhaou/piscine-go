package piscine

// findnextprime function
func FindNextPrime(nb int) int {
	if nb > 1 {
		if nb == 2 {
			return 2
		}
		for i := 2; i <= (nb / 2); i++ {
			if nb%2 != 0 {
				if nb%i == 0 {
					if nb != i {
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
