package piscine

func Split(s, sep string) []string {
	sl := len(s)
	sepl := len(sep)
	var arr []string
	start := 0
	for i := 0; i <= sl; i++ {
		if sepl+i <= sl {
			if s[i:sepl+i] == sep {
				arr = append(arr, s[start:i])
				start = i + sepl
			}
		}
	}
	arr = append(arr, s[start:])
	return arr
}

//Split("S8d9xnCVppsiZ<<==123==>>HuG5Akl26hK0y<<==123==>>HmaKELFI1wB81<<==123==>>VTNeBxYUCYcRA<<==123==>>KMzb4ycXLGV0X<<==123==>>T9JwDbQzL4oAS<<==123==>>KQYJJS37jEe1M<<==123==>>QemkDZAxBBgD6", "<<==123==>>")
//[]string{"S8d9xnCVppsiZ", "==123==>>HuG5Akl26hK0y", "==123==>>HmaKELFI1wB81", "==123==>>VTNeBxYUCYcRA", "==123==>>KMzb4ycXLGV0X", "==123==>>T9JwDbQzL4oAS", "==123==>>KQYJJS37jEe1M", "==123==>>Qem6"}
//[]string{"S8d9xnCVppsiZ", "HuG5Akl26hK0y", "HmaKELFI1wB81", "VTNeBxYUCYcRA", "KMzb4ycXLGV0X", "T9JwDbQzL4oAS", "KQYJJS37jEe1M", "QemkDZAxBBgD6"}
// exit status 1
