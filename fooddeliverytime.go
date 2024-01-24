package piscine

type food struct {
	perptime int
}

func FoodDeliveryTime(order string) int {
	if order == "burger" {
		burger := food{}
		burger.perptime = 15
		return burger.perptime
	}
	if order == "chips" {
		chips := food{}
		chips.perptime = 10
		return chips.perptime
	}
	if order == "nuggets" {
		nuggets := food{}
		nuggets.perptime = 12
		return nuggets.perptime
	}

	return 404
}
