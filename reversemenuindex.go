package piscine

func ReverseMenuIndex(menu []string) []string {
	newMenu := make([]string, len(menu))
	in := 0
	for i := len(menu) - 1; i >= 0; i-- {
		newMenu[in] = menu[i]
		in++
	}
	return newMenu
}
