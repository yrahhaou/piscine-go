package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	burger := food{15}
	chips := food{10}
	buggets := food{12}

	if order == "burger" {
		return burger.preptime
	}
	if order == "chips" {
		return chips.preptime
	}
	if order == "nuggets" {
		return buggets.preptime
	}
	return 404
}
