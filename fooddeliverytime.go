package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// Create a menu using the food struct
	menu := map[string]food{
		"burger":  {preptime: 15},
		"chips":   {preptime: 10},
		"nuggets": {preptime: 12},
	}

	// Check if the ordered item exists in the menu
	if item, exists := menu[order]; exists {
		return item.preptime
	}

	// Return -1 for items not found (error case)
	return -1
}
