package piscine

func LoafOfBread(str string) string {
	if len(str) == 0 {
		return "\n"
	} else if len(str) < 5 {
		return "Invalid Output\n"
	} else {
		response := ""
		i := 0
		for _, z := range str {
			if i%6 != 5 && z == ' ' {
				continue
			}
			if i%6 == 5 {
				response += " "
			} else {
				response += string(z)
			}
			i++
		}
		for i := len(response) - 1; i >= 0; i-- {
			if response[i] != ' ' {
				response = response[:i+1]
				break
			}
		}
		return response + "\n"
	}
}
