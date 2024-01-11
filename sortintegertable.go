package piscine

func SortIntegerTable(table []int) {
	x := true
	for x {
		x = false
		for i := 0; i < len(table)-1; i++ {
			if table[i] > table[i+1] {
				t1 := table[i]
				t2 := table[i+1]
				table[i] = t2
				table[i+1] = t1
				x = true
			}
		}
	}
}
