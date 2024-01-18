package piscine

func ConcatParams(args []string) string {
	var str string
	for in, it := range args {
		str += it
		if in < len(args)-1 {
			str += "\n"
		}
	}
	return str
}
