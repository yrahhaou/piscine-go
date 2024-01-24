package piscine

func JumpOver(str string) string {
	newStr := ""
	if len(str) < 3 || str == "" {
		newStr += string('\n')
	} else {
		in := 3
		for i, r := range str {
			if i+1 == in {
				newStr += string(r)
				in += 3
			}
		}
		newStr += string('\n')
	}
	return newStr
}

// s:=""
// for i,v:=range str{
// 	if (i+1)%3==0{
// 		res+=string(v)
// 	}
// }
