package main

import "fmt"

func main() {
	// 	day := 3

	// 	switch day {
	// 	case 1:
	// 		fmt.Println("Monday")
	// 	case 2:
	// 		fmt.Println("Tuesday")
	// 	case 3:
	// 		fmt.Println("Wednesday")
	// 	case 4:
	// 		fmt.Println("Thursday")
	// 	default:
	// 		fmt.Println("Another day")
	// 	}
	// }

	//  temperature
	temperature := 10
	switch {
	case temperature <= 0:
		fmt.Println("Freezing weather")
	case temperature > 0 && temperature <= 10:
		fmt.Println("Very Cold weather")
	case temperature > 10 && temperature <= 20:
		fmt.Println("Cold weather")
	case temperature > 20 && temperature <= 30:
		fmt.Println("Normal in Temp")
	case temperature > 30 && temperature <= 40:
		fmt.Println("Its Hot")
	default:
		fmt.Println("Its Very Hot")
	}
}
