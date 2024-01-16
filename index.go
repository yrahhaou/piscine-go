package piscine

func Index(s string, toFind string) int {
	str := ""
	index := 0
	instr := false
	for i, r := range s {
		if len(toFind) == 1 {
			if string(r) == toFind {
				return i
			}
		} else {
			for j, b := range toFind {
				if j == 0 && r == b {
					index = i
					instr = true
					break
				}
			}
			if instr {
				if i < (len(toFind) + index) {
					str += string(r)
				}
			}
		}
	}
	if str == toFind {
		return index
	}
	return -1
}
