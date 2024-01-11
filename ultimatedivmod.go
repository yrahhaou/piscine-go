package piscine

func UltimateDivMod(a *int, b *int) {
	av := *a
	bv := *b

	*a = av / bv
	*b = av % bv
}
